//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

// The WebGL2/WebGL1 presenter: context setup, the Sink wiring, texture
// caches and the per-frame flush.

package webgl

import (
	"fmt"
	"math"
	"syscall/js"
	"weak"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

const (
	textPad = 1
)

// GL constants, from the WebGL1/2 IDL.
const (
	glArrayBuffer       = 0x8892
	glDynamicDraw       = 0x88E8
	glTriangles         = 0x0004
	glFloat             = 0x1406
	glBlend             = 0x0BE2
	glOne               = 0x0001
	glOneMinusSrcAlpha  = 0x0303
	glConstantColor     = 0x8001
	glOneMinusSrcColor  = 0x0301
	glScissorTest       = 0x0C11
	glColorBufferBit    = 0x4000
	glTexture2D         = 0x0DE1
	glTexture0          = 0x84C0
	glRGBA              = 0x1908
	glUnsignedByte      = 0x1401
	glTextureMinFilter  = 0x2801
	glTextureMagFilter  = 0x2800
	glTextureWrapS      = 0x2802
	glTextureWrapT      = 0x2803
	glLinear            = 0x2601
	glNearest           = 0x2600
	glClampToEdge       = 0x812F
	glUnpackFlipY       = 0x9240
	glUnpackPremultiply = 0x9241
	glMaxTextureSize    = 0x0D33
	glVertexShader      = 0x8B31
	glFragmentShader    = 0x8B30
	glCompileStatus     = 0x8B81
	glLinkStatus        = 0x8B82
)

// Backend is the WebGL presenter of a gpu.Sink stream.
type Backend struct {
	targets frame.Targets
	canvas  js.Value
	gl      js.Value
	webgl2  bool

	prog      js.Value
	vbo       js.Value
	blank     js.Value
	u8        js.Value // scratch Uint8Array for vertex and pixel upload
	maxTexDim int

	viewLoc js.Value

	textures  []js.Value
	freeSlots []int // reusable slots, valid from the next frame
	freeNext  []int
	pending   []js.Value // textures to delete after the frame

	images *frame.Cache[imageKey, *imageEntry]
	meshes *frame.Cache[meshKey, *meshEntry]

	textCanvas js.Value
	textCtx    js.Value
	texts      *frame.Cache[textKey, *textEntry]

	batch frame.Builder

	fbW, fbH    int
	curScissor  [4]int
	scissorOn   bool
	canvasW     int
	canvasH     int
	maxTextures int
	sink        *gpu.FuncSink
	drawErr     error
	closed      bool
}

type imageKey struct {
	key     gpu.PixmapKey
	ptr     uintptr
	w, h    int
	format  int
	nearest bool
}

type imageEntry struct {
	tex      js.Value
	slot     int
	volatile bool
}

type textKey struct {
	gen    *gpu.TextGeneration
	family string
	flags  int
	size   float32
	text   string
}

type meshKey struct {
	id      weak.Pointer[gpu.Texture]
	nearest bool
}

type meshEntry struct {
	tex  js.Value
	slot int
	gen  uint32
}

type textEntry struct {
	tex      js.Value
	slot     int
	w, h     float32
	baseline float32 // quad top to baseline
	left     float32
}

// New creates a backend on the canvas with the given element id.
func New(canvasID string) (*Backend, error) {
	return NewWithConfig(Config{CanvasID: canvasID})
}

// NewWithConfig creates a backend on the configured canvas.
func NewWithConfig(cfg Config) (*Backend, error) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		return nil, ErrNoDocument
	}

	if cfg.CanvasID == "" {
		return nil, ErrNoCanvas
	}

	el := doc.Call("getElementById", cfg.CanvasID)
	if !el.Truthy() {
		return nil, ErrNoCanvas
	}

	return newBackend(el, cfg)
}

// NewFromElement creates a backend on an existing canvas element. The
// element is a js.Value of a canvas; Config defaults apply.
func NewFromElement(el any) (*Backend, error) {
	return NewFromElementWithConfig(el, Config{})
}

// NewFromElementWithConfig creates a backend on an existing canvas element;
// cfg.CanvasID is ignored.
func NewFromElementWithConfig(el any, cfg Config) (*Backend, error) {
	v, ok := el.(js.Value)
	if !ok || !v.Truthy() {
		return nil, ErrNoCanvas
	}

	return newBackend(v, cfg)
}

// Available reports whether a detached canvas can create a WebGL context.
func Available() bool {
	var canvas js.Value

	if doc := js.Global().Get("document"); doc.Truthy() {
		canvas = doc.Call("createElement", "canvas")
	} else if ctor := js.Global().Get("OffscreenCanvas"); ctor.Truthy() {
		canvas = ctor.New(1, 1)
	}

	return canvas.Truthy() && probeWebGL(canvas)
}

func probeWebGL(canvas js.Value) bool {
	gl := canvas.Call("getContext", "webgl2")
	if !gl.Truthy() {
		gl = canvas.Call("getContext", "webgl")
	}

	if !gl.Truthy() {
		return false
	}

	if ext := gl.Call("getExtension", "WEBGL_lose_context"); ext.Truthy() {
		ext.Call("loseContext")
	}

	return true
}

func newBackend(el js.Value, cfg Config) (*Backend, error) {
	if el.Type() != js.TypeObject {
		return nil, ErrNoCanvas
	}

	attrs := js.ValueOf(map[string]any{
		"alpha":                 !cfg.Opaque,
		"antialias":             !cfg.NoAntialias,
		"premultipliedAlpha":    true,
		"preserveDrawingBuffer": cfg.PreserveDrawingBuffer,
		"depth":                 false,
		"stencil":               false,
	})
	gl := el.Call("getContext", "webgl2", attrs)
	webgl2 := gl.Truthy()

	if !webgl2 {
		gl = el.Call("getContext", "webgl", attrs)
		if !gl.Truthy() {
			return nil, ErrNoContext
		}
	}

	b := &Backend{
		canvas:      el,
		gl:          gl,
		webgl2:      webgl2,
		images:      frame.NewCache[imageKey, *imageEntry](cfg.MaxTextures),
		meshes:      frame.NewCache[meshKey, *meshEntry](cfg.MaxTextures),
		maxTextures: cfg.MaxTextures,
	}
	if err := b.initProgram(); err != nil {
		return nil, err
	}

	if !cfg.NoText {
		b.initText()
	}

	b.initSink()

	if cfg.PreserveDrawingBuffer {
		b.sink.SampleFunc = b.sample
	}

	return b, nil
}

// Sink returns the callbacks to install with gpu.Raster.AttachSink.
func (b *Backend) Sink() gpu.Sink {
	if b.sink == nil {
		b.initSink()
	}

	return b.sink
}

// Err reports a mesh upload failure until the next frame starts.
func (b *Backend) Err() error {
	return b.drawErr
}

// Canvas returns the canvas element, as a js.Value.
func (b *Backend) Canvas() js.Value {
	return b.canvas
}

// GL returns the WebGL rendering context, as a js.Value.
func (b *Backend) GL() js.Value {
	return b.gl
}

// WebGL2 reports whether the context is WebGL2 (else WebGL1).
func (b *Backend) WebGL2() bool {
	return b.webgl2
}

func buildProgram(gl js.Value) (js.Value, error) {
	vs, err := compileShader(gl, glVertexShader, frame.VertexShaderES)
	if err != nil {
		return js.Value{}, err
	}

	fs, err := compileShader(gl, glFragmentShader, frame.FragmentShaderES)
	if err != nil {
		gl.Call("deleteShader", vs)

		return js.Value{}, err
	}

	prog := gl.Call("createProgram")
	gl.Call("attachShader", prog, vs)
	gl.Call("attachShader", prog, fs)
	gl.Call("linkProgram", prog)
	gl.Call("deleteShader", vs)
	gl.Call("deleteShader", fs)

	if !gl.Call("getProgramParameter", prog, glLinkStatus).Truthy() {
		log := gl.Call("getProgramInfoLog", prog).String()
		gl.Call("deleteProgram", prog)

		return js.Value{}, fmt.Errorf("webgl: link program: %s", log)
	}

	return prog, nil
}

func compileShader(gl js.Value, kind int, src string) (js.Value, error) {
	sh := gl.Call("createShader", kind)
	gl.Call("shaderSource", sh, src)
	gl.Call("compileShader", sh)

	if !gl.Call("getShaderParameter", sh, glCompileStatus).Truthy() {
		log := gl.Call("getShaderInfoLog", sh).String()
		gl.Call("deleteShader", sh)

		return js.Value{}, fmt.Errorf("webgl: compile shader: %s", log)
	}

	return sh, nil
}

// metric reads a TextMetrics field, 0 when the browser omits it.
func metric(m js.Value, name string) float64 {
	if v := m.Get(name); v.Type() == js.TypeNumber {
		return v.Float()
	}

	return 0
}

// Close releases the GL objects. Callbacks become no-ops; the canvas stays.
func (b *Backend) Close() {
	if b.closed {
		return
	}

	b.closed = true
	b.targets.Close()

	for _, t := range b.textures {
		if t.Truthy() {
			b.gl.Call("deleteTexture", t)
		}
	}

	if b.blank.Truthy() {
		b.gl.Call("deleteTexture", b.blank)
	}

	if b.vbo.Truthy() {
		b.gl.Call("deleteBuffer", b.vbo)
	}

	if b.prog.Truthy() {
		b.gl.Call("deleteProgram", b.prog)
	}

	b.textures = nil
	b.pending = nil
	b.images = nil
	b.meshes = nil
	b.texts = nil
	b.sink = &gpu.FuncSink{}
}

// initProgram builds the shader program, the vertex buffer and the blank
// texture, and sets the fixed GL state.
func (b *Backend) initProgram() error {
	gl := b.gl

	prog, err := buildProgram(gl)
	if err != nil {
		return err
	}

	b.prog = prog
	b.vbo = gl.Call("createBuffer")
	b.bindProgram()

	b.maxTexDim = gl.Call("getParameter", glMaxTextureSize).Int()

	b.blank = b.newTexture(true)
	b.uploadBytes(b.blank, []byte{255, 255, 255, 255}, 1, 1)

	return nil
}

func (b *Backend) bindProgram() {
	gl, prog := b.gl, b.prog
	gl.Call("useProgram", prog)
	gl.Call("uniform1i", gl.Call("getUniformLocation", prog, "u_tex"), 0)

	b.viewLoc = gl.Call("getUniformLocation", prog, "u_view")
	gl.Call("activeTexture", glTexture0)

	gl.Call("bindBuffer", glArrayBuffer, b.vbo)

	loc := func(name string) js.Value { return gl.Call("getAttribLocation", prog, name) }
	pos, col, uv := loc("a_pos"), loc("a_col"), loc("a_uv")

	if pos.Int() >= 0 {
		gl.Call("enableVertexAttribArray", pos)
		gl.Call("vertexAttribPointer", pos, 2, glFloat, false, frame.VertexBytes, frame.PosOffset)
	}

	if col.Int() >= 0 {
		gl.Call("enableVertexAttribArray", col)
		gl.Call("vertexAttribPointer", col, 4, glFloat, false, frame.VertexBytes, frame.ColOffset)
	}

	if uv.Int() >= 0 {
		gl.Call("enableVertexAttribArray", uv)
		gl.Call("vertexAttribPointer", uv, 2, glFloat, false, frame.VertexBytes, frame.UVOffset)
	}

	gl.Call("disable", 0x0B71) // DEPTH_TEST
	gl.Call("disable", 0x0B44) // CULL_FACE
	gl.Call("enable", glBlend)
	gl.Call("blendFunc", glOne, glOneMinusSrcAlpha)
	gl.Call("blendEquation", 0x8006) // FUNC_ADD
}

// initText creates the offscreen scratch canvas of the text fallback; a
// missing document/OffscreenCanvas leaves the text path off, not broken.
func (b *Backend) initText() {
	if b.maxTexDim < 1 {
		return // no usable texture limit: leave text off
	}

	var canvas js.Value

	if doc := js.Global().Get("document"); doc.Truthy() {
		canvas = doc.Call("createElement", "canvas")
	} else if ctor := js.Global().Get("OffscreenCanvas"); ctor.Truthy() {
		canvas = ctor.New(1, 1)
	}

	if !canvas.Truthy() {
		return
	}

	ctx := canvas.Call("getContext", "2d")
	if !ctx.Truthy() {
		return
	}

	b.textCanvas, b.textCtx = canvas, ctx
	b.texts = frame.NewCache[textKey, *textEntry](b.maxTextures)
}

// initSink wires the Sink callbacks. Image and Text are the presenter's
// own; the builder owns the rest, including Font.
func (b *Backend) initSink() {
	s := b.batch.Sink()

	s.BeginFrameFunc = b.beginFrame
	s.EndFrameFunc = b.endFrame
	s.ImageFunc = b.drawImage
	s.MeshFunc = b.drawMesh

	if b.textCtx.Truthy() {
		s.MeasureTextFunc = b.measureText
		s.TextFunc = b.drawText
	}

	b.sink = s
	b.targets.Bind(s, &b.batch, &Device{b}, b.maxTexDim, true, b.newSurface)
}

func (b *Backend) sample(x, y int) (uint32, bool) {
	if b.closed {
		return 0, false
	}

	if x < 0 || y < 0 || x >= b.fbW || y >= b.fbH {
		return 0, false
	}

	buf := js.Global().Get("Uint8Array").New(4)
	b.gl.Call("readPixels", x, b.fbH-1-y, 1, 1, glRGBA, glUnsignedByte, buf)

	var px [4]byte

	js.CopyBytesToGo(px[:], buf)

	return uint32(px[0])<<16 | uint32(px[1])<<8 | uint32(px[2]), b.gl.Call("getError").Int() == 0
}

// beginFrame resizes the canvas when the frame size changed, resets the
// clip and starts a new batch.
func (b *Backend) beginFrame(w, h int) {
	if b.closed || w <= 0 || h <= 0 {
		return
	}

	b.drawErr = nil
	if b.canvasW != w || b.canvasH != h {
		b.canvas.Set("width", w)
		b.canvas.Set("height", h)

		b.canvasW, b.canvasH = w, h
	}

	b.fbW, b.fbH = w, h
	b.freeSlots = append(b.freeSlots, b.freeNext...)
	b.freeNext = b.freeNext[:0]
	b.gl.Call("viewport", 0, 0, w, h)
	b.gl.Call("uniform2f", b.viewLoc, w, h)
	b.gl.Call("disable", glScissorTest)

	b.scissorOn = false
	b.batch.Begin(w, h)
}

// endFrame uploads the vertex buffer once and replays the draw ranges.
func (b *Backend) endFrame() error {
	defer b.targets.End()

	if b.closed {
		return b.Err()
	}

	draws := b.batch.Draws()
	if data := b.batch.Data(); len(data) > 0 && len(draws) > 0 {
		view := b.scratch(len(data))
		js.CopyBytesToJS(view, data)
		b.gl.Call("bindBuffer", glArrayBuffer, b.vbo)
		b.gl.Call("bufferData", glArrayBuffer, view, glDynamicDraw)
	}

	for _, d := range draws {
		b.setScissor(d.Scissor)

		switch d.Kind {
		case frame.DrawClear:
			b.gl.Call("clearColor", d.Color[0], d.Color[1], d.Color[2], d.Color[3])
			b.gl.Call("clear", glColorBufferBit)
		case frame.DrawTriangles, frame.DrawLCD:
			if d.Kind == frame.DrawLCD {
				b.gl.Call("blendColor", d.Color[0], d.Color[1], d.Color[2], 1)
				b.gl.Call("blendFuncSeparate", glConstantColor, glOneMinusSrcColor, glOne, glOneMinusSrcAlpha)
			}

			tex := b.blank
			if d.Texture <= frame.TargetSlot {
				tex = frame.Sample[*surface](&b.targets, d.Texture).tex
			} else if d.Texture >= 0 && d.Texture < len(b.textures) {
				tex = b.textures[d.Texture]
			}

			b.gl.Call("bindTexture", glTexture2D, tex)
			b.gl.Call("drawArrays", glTriangles, d.First, d.Count)

			if d.Kind == frame.DrawLCD {
				b.gl.Call("blendFunc", glOne, glOneMinusSrcAlpha)
			}
		}
	}

	b.deletePending()

	return b.Err()
}

// setScissor applies a draw's clip in GL's bottom-left coordinates.
func (b *Backend) setScissor(s [4]int) {
	if s[2] <= 0 || s[3] <= 0 {
		if b.scissorOn {
			b.gl.Call("disable", glScissorTest)

			b.scissorOn = false
		}

		return
	}

	if b.scissorOn && b.curScissor == s {
		return
	}

	if !b.scissorOn {
		b.gl.Call("enable", glScissorTest)

		b.scissorOn = true
	}

	b.curScissor = s
	b.gl.Call("scissor", s[0], b.fbH-s[1]-s[3], s[2], s[3])
}

// scratch returns a Uint8Array view of at least n bytes.
func (b *Backend) scratch(n int) js.Value {
	if !b.u8.Truthy() || b.u8.Length() < n {
		b.u8 = js.Global().Get("Uint8Array").New(n)
	}

	return b.u8.Call("subarray", 0, n)
}

// newTexture creates a texture with clamped, filtered sampling.
func (b *Backend) newTexture(nearest bool) js.Value {
	gl := b.gl
	t := gl.Call("createTexture")
	filter := glLinear

	if nearest {
		filter = glNearest
	}

	gl.Call("bindTexture", glTexture2D, t)
	gl.Call("texParameteri", glTexture2D, glTextureMinFilter, filter)
	gl.Call("texParameteri", glTexture2D, glTextureMagFilter, filter)
	gl.Call("texParameteri", glTexture2D, glTextureWrapS, glClampToEdge)
	gl.Call("texParameteri", glTexture2D, glTextureWrapT, glClampToEdge)

	return t
}

// uploadBytes uploads RGBA8 rows without applying alpha a second time.
func (b *Backend) uploadBytes(tex js.Value, data []byte, w, h int) {
	if len(data) < w*h*4 {
		return
	}

	b.gl.Call("bindTexture", glTexture2D, tex)

	view := b.scratch(len(data))
	js.CopyBytesToJS(view, data)
	b.gl.Call("pixelStorei", glUnpackFlipY, false)
	b.gl.Call("pixelStorei", glUnpackPremultiply, false)
	b.gl.Call("texImage2D", glTexture2D, 0, glRGBA, w, h, 0, glRGBA, glUnsignedByte, view)
}

// addTexture records a texture and returns its draw slot.
func (b *Backend) addTexture(t js.Value) int {
	if n := len(b.freeSlots); n > 0 {
		s := b.freeSlots[n-1]

		b.freeSlots = b.freeSlots[:n-1]
		b.textures[s] = t

		return s
	}

	b.textures = append(b.textures, t)

	return len(b.textures) - 1
}

// release and deletePending keep evicted textures alive until the frame
// that may still draw them is flushed.
func (b *Backend) release(t js.Value, slot int) {
	b.pending = append(b.pending, t)
	b.freeNext = append(b.freeNext, slot)
}

func (b *Backend) deletePending() {
	for _, t := range b.pending {
		b.gl.Call("deleteTexture", t)
	}

	b.pending = b.pending[:0]
}

// drawImage uploads a pixmap by content key and draws its quad.
func (b *Backend) drawImage(x, y, w, h float32, img *gpu.Pixmap, src *[4]float32,
	alpha float32, flags int,
) {
	if b.closed {
		return
	}

	if !frame.VisibleImage(img, w, h, alpha) {
		return
	}

	uv, ok := frame.ImageSourceUV(img.W, img.H, src)
	if !ok {
		return // empty or fully clipped source: the CPU path draws nothing
	}

	slot := b.imageSlot(img, flags)
	if slot < 0 {
		return
	}

	// straight white: the builder premultiplies once, as the native presenters do
	c := [4]float32{1, 1, 1, alpha}
	b.batch.TexturedQuad([4]float32{x, y, w, h}, uv, c, slot)
}

func (b *Backend) imageSlot(img *gpu.Pixmap, flags int) int {
	if !frame.TextureFits(img.W, img.H, b.maxTexDim) {
		return -1
	}

	volatile := img.Key == (gpu.PixmapKey{})
	nearest := flags&gpu.ImageNearest != 0
	k := imageKey{w: img.W, h: img.H, format: int(img.Format), nearest: nearest}

	if volatile {
		k.ptr = frame.PixmapPtr(img)
	} else {
		k.key = img.Key
	}

	if e, _ := b.images.Get(k); e != nil {
		if volatile {
			if data := frame.PixmapRGBA(img); data != nil {
				b.uploadBytes(e.tex, data, img.W, img.H)
			}
		}

		return e.slot
	}

	data := frame.PixmapRGBA(img)
	if data == nil {
		return -1
	}

	tex := b.newTexture(nearest)
	b.uploadBytes(tex, data, img.W, img.H)

	e := &imageEntry{tex: tex, slot: b.addTexture(tex), volatile: volatile}
	if old, ok := b.images.Put(k, e); ok {
		b.release(old.tex, old.slot)
	}

	return e.slot
}

// drawMesh draws an indexed mesh, uploading its gpu texture on first use
// and on every update generation.
func (b *Backend) drawMesh(vtx []gpu.MeshVertex, idx []uint32, tex *gpu.Texture, flags int, ox, oy float32) {
	if b.closed || b.drawErr != nil || len(vtx) == 0 || len(idx) < 3 {
		return
	}

	slot := frame.BlankTexture
	if tex != nil {
		slot = b.meshSlot(tex, flags)
		if slot < 0 {
			return
		}
	}

	b.batch.Mesh(vtx, idx, slot, ox, oy)
}

func (b *Backend) meshSlot(id *gpu.Texture, flags int) int {
	w, h, data, gen, err := frame.MeshTexture(id, b.maxTexDim)
	if err != nil {
		b.drawErr = fmt.Errorf("webgl: %w", err)

		return -1
	}

	nearest := flags&gpu.MeshNearest != 0
	k := meshKey{id: weak.Make(id), nearest: nearest}

	if e, ok := b.meshes.Get(k); ok && e.gen == gen {
		return e.slot
	}

	tex := b.newTexture(nearest)
	b.uploadBytes(tex, frame.PremultiplyRGBA(data), w, h)

	if code := b.gl.Call("getError").Int(); code != 0 || !tex.Truthy() {
		b.gl.Call("deleteTexture", tex)

		b.drawErr = fmt.Errorf("webgl: mesh texture %d upload failed: 0x%04x", id, code)

		return -1
	}

	e := &meshEntry{tex: tex, slot: b.addTexture(tex), gen: gen}
	if old, ok := b.meshes.Put(k, e); ok {
		b.release(old.tex, old.slot)
	}

	return e.slot
}

// drawText caches one texture per font, mode, size and string.
func (b *Backend) drawText(x, y float32, text string, size float32, rgba [4]float32) {
	if b.closed || text == "" {
		return
	}

	if !(rgba[3] > 0) || !(size > 0) || !b.textCtx.Truthy() {
		return
	}

	k := textKey{
		gen:    b.batch.TextResources().TextGeneration(),
		family: b.batch.FontFamily(),
		flags:  b.batch.FontFlags(),
		size:   size,
		text:   text,
	}
	e, _ := b.texts.Get(k)

	if e == nil {
		e = b.makeText(k)
		if e == nil {
			return
		}
	}

	if k.flags&int(gpu.TextModeMask) != 0 {
		x = float32(math.Floor(float64(x) + 0.5))
		y = float32(math.Floor(float64(y) + 0.5))
	}

	b.batch.TextQuad([4]float32{x - e.left, y - e.baseline, e.w, e.h}, rgba, e.slot)
}

func (b *Backend) measureText(family string, flags int, size float32, text string) (float32, bool) {
	if flags&int(gpu.TextModeMask) != 0 {
		return b.batch.TextResources().MeasureText(family, flags, size, text)
	}

	if !b.textCtx.Truthy() {
		return 0, false
	}

	b.textCtx.Set("font", cssFont(family, flags, size))

	width := b.textCtx.Call("measureText", text).Get("width")
	if width.Type() != js.TypeNumber {
		return 0, false
	}

	return float32(width.Float()), true
}

// makeText rasterizes one string into a texture. measureText needs a font
// set on the canvas, and setting width/height resets the 2D state, so the
// font is set again after the resize.
func (b *Backend) makeText(k textKey) *textEntry {
	if k.flags&int(gpu.TextModeMask) != 0 {
		run, _ := b.batch.TextResources().PrepareText(k.family, k.flags, k.size, k.text)
		_, w, h, ox, oy, ok := run.Mask()

		if !ok || !frame.TextureFits(w, h, b.maxTexDim) {
			return nil
		}

		tex := b.newTexture(true)
		b.uploadBytes(tex, frame.TextRGBA(run), w, h)

		return b.cacheText(k, tex, w, h, float32(ox), float32(oy))
	}

	c, ctx := b.textCanvas, b.textCtx
	font := cssFont(k.family, k.flags, k.size)

	c.Set("width", 1)
	c.Set("height", 1)
	ctx.Set("font", font)

	m := ctx.Call("measureText", k.text)
	width := float32(m.Get("width").Float())
	up, down := fontBox(metric(m, "fontBoundingBoxAscent"),
		metric(m, "fontBoundingBoxDescent"), k.size)
	cw := int(math.Ceil(float64(width))) + 2*textPad
	ch := int(math.Ceil(float64(up+down))) + 2*textPad

	if !frame.TextureFits(cw, ch, b.maxTexDim) {
		return nil
	}

	c.Set("width", cw)
	c.Set("height", ch)
	ctx.Set("font", font)
	ctx.Set("textBaseline", "alphabetic")
	ctx.Set("textAlign", "left")
	ctx.Set("fillStyle", "#ffffff")

	if k.flags&gpu.FontShadow != 0 {
		// Match the 1:2:1 kernel's variance using the browser font.
		ctx.Set("filter", "blur(0.707px)")
	}

	ctx.Call("clearRect", 0, 0, cw, ch)
	ctx.Call("fillText", k.text, textPad, float64(textPad)+float64(up))

	tex := b.newTexture(false)
	b.gl.Call("pixelStorei", glUnpackFlipY, false)
	b.gl.Call("pixelStorei", glUnpackPremultiply, true)
	b.gl.Call("texImage2D", glTexture2D, 0, glRGBA, glRGBA, glUnsignedByte, c)
	b.gl.Call("pixelStorei", glUnpackPremultiply, false)

	return b.cacheText(k, tex, cw, ch, textPad, float32(textPad)+up)
}

func (b *Backend) cacheText(k textKey, tex js.Value, cw, ch int, left, baseline float32) *textEntry {
	e := &textEntry{
		tex: tex, slot: b.addTexture(tex),
		w: float32(cw), h: float32(ch),
		baseline: baseline, left: left,
	}
	if old, ok := b.texts.Put(k, e); ok {
		b.release(old.tex, old.slot)
	}

	return e
}

func (b *Backend) newSurface(w, h int) (frame.Surface, error) {
	gl := b.gl
	s := &surface{b: b, tex: b.newTexture(false), fb: gl.Call("createFramebuffer")}

	if !s.fb.Truthy() || !s.tex.Truthy() {
		s.Release()

		return nil, gpu.ErrTarget
	}

	gl.Call("texImage2D", glTexture2D, 0, glRGBA, w, h, 0, glRGBA, glUnsignedByte, js.Null())
	gl.Call("bindTexture", glTexture2D, js.Null())
	gl.Call("bindFramebuffer", glFramebuffer, s.fb)

	defer gl.Call("bindFramebuffer", glFramebuffer, js.Null())

	gl.Call("framebufferTexture2D", glFramebuffer, 0x8ce0, glTexture2D, s.tex, 0)

	if status := gl.Call("checkFramebufferStatus", glFramebuffer).Int(); status != 0x8cd5 {
		s.Release()

		return nil, fmt.Errorf("webgl: widget framebuffer %#x", status)
	}

	return s, nil
}

func (b *Backend) restoreUI() {
	gl := b.gl
	gl.Call("bindFramebuffer", glFramebuffer, js.Null())
	gl.Call("colorMask", true, true, true, true)
	gl.Call("disable", 0x0b90)
	gl.Call("disable", 0x80a0)
	gl.Call("disable", 0x809e)
	gl.Call("disable", glScissorTest)

	b.scissorOn = false

	gl.Call("pixelStorei", glUnpackFlipY, false)
	gl.Call("pixelStorei", glUnpackPremultiply, false)
	gl.Call("pixelStorei", 0x0cf5, 4)
	b.restoreAttributes()

	if b.webgl2 {
		gl.Call("bindSampler", 0, js.Null())
		gl.Call("disable", 0x8c89)
		gl.Call("bindBuffer", 0x88ec, js.Null())
		gl.Call("bindBuffer", 0x88eb, js.Null())

		for _, key := range []int{0x0cf2, 0x0cf3, 0x0cf4, 0x806d, 0x806e} {
			gl.Call("pixelStorei", key, 0)
		}
	}

	b.bindProgram()
	gl.Call("viewport", 0, 0, b.fbW, b.fbH)
	gl.Call("uniform2f", b.viewLoc, b.fbW, b.fbH)
}

func (b *Backend) restoreAttributes() {
	gl := b.gl
	api, method := gl, "vertexAttribDivisor"

	if b.webgl2 {
		gl.Call("bindVertexArray", js.Null())
	} else {
		if vao := gl.Call("getExtension", "OES_vertex_array_object"); vao.Truthy() {
			vao.Call("bindVertexArrayOES", js.Null())
		}

		api, method = gl.Call("getExtension", "ANGLE_instanced_arrays"), "vertexAttribDivisorANGLE"
		if !api.Truthy() {
			return
		}
	}

	for _, name := range []string{"a_pos", "a_col", "a_uv"} {
		if loc := gl.Call("getAttribLocation", b.prog, name).Int(); loc >= 0 {
			api.Call(method, loc, 0)
		}
	}
}
