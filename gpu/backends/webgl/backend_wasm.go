//go:build js && wasm

// The WebGL2/WebGL1 presenter: context setup, the Sink wiring, texture
// caches and the per-frame flush.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package webgl

import (
	"fmt"
	"math"
	"reflect"
	"sync"
	"syscall/js"

	"github.com/emad-elsaid/bui-go/gpu"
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

// The shader pair is GLSL 100, so one program runs on WebGL1 and WebGL2.
const vertexShaderSrc = `
attribute vec2 a_pos;
attribute vec4 a_col;
attribute vec2 a_uv;
uniform vec2 u_view;
varying vec4 v_col;
varying vec2 v_uv;
void main() {
	v_col = a_col;
	v_uv = a_uv;
	gl_Position = vec4(a_pos.x / u_view.x * 2.0 - 1.0,
		1.0 - a_pos.y / u_view.y * 2.0, 0.0, 1.0);
}`

const fragmentShaderSrc = `
precision mediump float;
uniform sampler2D u_tex;
varying vec4 v_col;
varying vec2 v_uv;
void main() {
	gl_FragColor = v_col * texture2D(u_tex, v_uv);
}`

// Backend is the WebGL presenter of a gpu.Sink stream.
type Backend struct {
	canvas js.Value
	gl     js.Value
	webgl2 bool

	prog   js.Value
	vbo    js.Value
	blank  js.Value
	u8     js.Value // scratch Uint8Array for vertex and pixel upload
	maxTex int

	viewLoc js.Value

	textures  []js.Value
	freeSlots []int // reusable slots, valid from the next frame
	freeNext  []int
	pending   []js.Value // textures to delete after the frame

	images     map[imageKey]*imageEntry
	imageOrder []imageKey

	meshes    map[meshKey]*meshEntry
	meshOrder []meshKey

	textCanvas js.Value
	textCtx    js.Value
	text       textCache

	batch Builder

	fbW, fbH    int
	curScissor  [4]int
	scissorOn   bool
	canvasW     int
	canvasH     int
	maxTextures int
	sink        *gpu.Sink
	caps        gpu.Capabilities
	closed      bool
}

type imageKey struct {
	key    uint64
	ptr    uintptr
	w, h   int
	format int
}

type imageEntry struct {
	tex      js.Value
	slot     int
	volatile bool
}

type textKey struct {
	family string
	flags  int
	size   float32
	text   string
}

type meshKey struct {
	id      int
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
}

type textCache struct {
	entries map[textKey]*textEntry
	order   []textKey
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
	v, ok := el.(js.Value)
	if !ok || !v.Truthy() {
		return nil, ErrNoCanvas
	}
	return newBackend(v, Config{})
}

// Available reports whether a detached canvas can create a WebGL context.
func Available() bool {
	availableOnce.Do(func() { availableResult = probeWebGL() })
	return availableResult
}

var (
	availableOnce   sync.Once
	availableResult bool
)

func probeWebGL() bool {
	var canvas js.Value
	if doc := js.Global().Get("document"); doc.Truthy() {
		canvas = doc.Call("createElement", "canvas")
	} else if ctor := js.Global().Get("OffscreenCanvas"); ctor.Truthy() {
		canvas = ctor.New(1, 1)
	}
	if !canvas.Truthy() {
		return false
	}
	if canvas.Call("getContext", "webgl2").Truthy() {
		return true
	}
	return canvas.Call("getContext", "webgl").Truthy()
}

func newBackend(el js.Value, cfg Config) (*Backend, error) {
	if el.Type() != js.TypeObject {
		return nil, ErrNoCanvas
	}
	if cfg.MaxTextures <= 0 {
		cfg.MaxTextures = defaultMaxTextures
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
		images:      map[imageKey]*imageEntry{},
		meshes:      map[meshKey]*meshEntry{},
		maxTextures: cfg.MaxTextures,
	}
	if err := b.initProgram(); err != nil {
		return nil, err
	}
	if !cfg.NoText {
		b.initText()
	}
	b.initSink()
	return b, nil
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
	gl.Call("useProgram", prog)
	gl.Call("uniform1i", gl.Call("getUniformLocation", prog, "u_tex"), 0)
	b.viewLoc = gl.Call("getUniformLocation", prog, "u_view")
	gl.Call("activeTexture", glTexture0)

	b.vbo = gl.Call("createBuffer")
	gl.Call("bindBuffer", glArrayBuffer, b.vbo)
	loc := func(name string) js.Value { return gl.Call("getAttribLocation", prog, name) }
	pos, col, uv := loc("a_pos"), loc("a_col"), loc("a_uv")
	if pos.Int() >= 0 {
		gl.Call("enableVertexAttribArray", pos)
		gl.Call("vertexAttribPointer", pos, 2, glFloat, false, vertexBytes, 0)
	}
	if col.Int() >= 0 {
		gl.Call("enableVertexAttribArray", col)
		gl.Call("vertexAttribPointer", col, 4, glFloat, false, vertexBytes, 8)
	}
	if uv.Int() >= 0 {
		gl.Call("enableVertexAttribArray", uv)
		gl.Call("vertexAttribPointer", uv, 2, glFloat, false, vertexBytes, 24)
	}

	gl.Call("disable", 0x0B71) // DEPTH_TEST
	gl.Call("disable", 0x0B44) // CULL_FACE
	gl.Call("enable", glBlend)
	gl.Call("blendFunc", glOne, glOneMinusSrcAlpha)
	gl.Call("blendEquation", 0x8006) // FUNC_ADD
	b.maxTex = gl.Call("getParameter", glMaxTextureSize).Int()

	b.blank = b.newTexture(true)
	b.uploadBytes(b.blank, []byte{255, 255, 255, 255}, 1, 1, false)
	return nil
}

// initText creates the offscreen scratch canvas of the text fallback; a
// missing document/OffscreenCanvas leaves the text path off, not broken.
func (b *Backend) initText() {
	if b.maxTex < 1 {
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
	b.text.entries = map[textKey]*textEntry{}
}

// initSink wires the Sink callbacks. Image and Text are the presenter's
// own; the builder owns the rest, including Font.
func (b *Backend) initSink() {
	s := b.batch.Sink()
	s.BeginFrame = b.beginFrame
	s.EndFrame = b.endFrame
	s.Image = b.drawImage
	s.Mesh = b.drawMesh
	if b.textCtx.Truthy() {
		s.Text = b.drawText
	}
	b.sink = s
	b.caps = capabilities(b.textCtx.Truthy())
}

// Sink returns the callbacks to install with gpu.Raster.AttachSink.
func (b *Backend) Sink() *gpu.Sink {
	if b.sink == nil {
		b.initSink()
	}
	return b.sink
}

// Capabilities reports the callbacks this backend consumes.
func (b *Backend) Capabilities() gpu.Capabilities {
	if b.sink == nil {
		b.initSink()
	}
	return b.caps
}

// Canvas returns the canvas element, as a js.Value.
func (b *Backend) Canvas() js.Value { return b.canvas }

// GL returns the WebGL rendering context, as a js.Value.
func (b *Backend) GL() js.Value { return b.gl }

// WebGL2 reports whether the context is WebGL2 (else WebGL1).
func (b *Backend) WebGL2() bool { return b.webgl2 }

var _ gpu.Backend = (*Backend)(nil)

func buildProgram(gl js.Value) (js.Value, error) {
	vs, err := compileShader(gl, glVertexShader, vertexShaderSrc)
	if err != nil {
		return js.Value{}, err
	}
	fs, err := compileShader(gl, glFragmentShader, fragmentShaderSrc)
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

// beginFrame resizes the canvas when the frame size changed, resets the
// clip and starts a new batch.
func (b *Backend) beginFrame(w, h int) {
	if b.closed || w <= 0 || h <= 0 {
		return
	}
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
func (b *Backend) endFrame() {
	if b.closed {
		return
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
		case DrawClear:
			b.gl.Call("clearColor", d.Color[0], d.Color[1], d.Color[2], d.Color[3])
			b.gl.Call("clear", glColorBufferBit)
		case DrawTriangles:
			tex := b.blank
			if d.Texture >= 0 && d.Texture < len(b.textures) {
				tex = b.textures[d.Texture]
			}
			b.gl.Call("bindTexture", glTexture2D, tex)
			b.gl.Call("drawArrays", glTriangles, d.First, d.Count)
		}
	}
	b.deletePending()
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

// uploadBytes uploads RGBA8 rows; premultiply asks WebGL to premultiply
// while uploading, for CSS/Canvas sources.
func (b *Backend) uploadBytes(tex js.Value, data []byte, w, h int, premultiply bool) {
	if len(data) < w*h*4 {
		return
	}
	b.gl.Call("bindTexture", glTexture2D, tex)
	view := b.scratch(len(data))
	js.CopyBytesToJS(view, data)
	b.gl.Call("pixelStorei", glUnpackFlipY, false)
	b.gl.Call("pixelStorei", glUnpackPremultiply, premultiply)
	b.gl.Call("texImage2D", glTexture2D, 0, glRGBA, w, h, 0, glRGBA, glUnsignedByte, view)
	b.gl.Call("pixelStorei", glUnpackPremultiply, false)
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
	alpha float32, flags int) {
	if b.closed || img == nil || img.W <= 0 || img.H <= 0 || !(alpha > 0) ||
		w == 0 || h == 0 {
		return
	}
	slot := b.imageSlot(img, flags)
	if slot < 0 {
		return
	}
	c := [4]float32{alpha, alpha, alpha, alpha}
	b.batch.TexturedQuad([4]float32{x, y, w, h}, imageUV(img.W, img.H, src), c, slot)
}

func (b *Backend) imageSlot(img *gpu.Pixmap, flags int) int {
	volatile := img.Key == 0
	k := imageKey{w: img.W, h: img.H, format: int(img.Format)}
	if volatile {
		k.ptr = pixmapPtr(img)
	} else {
		k.key = img.Key
	}
	if e := b.images[k]; e != nil {
		if volatile {
			if data := pixmapRGBA(img); data != nil {
				b.uploadBytes(e.tex, data, img.W, img.H, false)
			}
		}
		return e.slot
	}
	data := pixmapRGBA(img)
	if data == nil {
		return -1
	}
	tex := b.newTexture(flags&gpu.ImageNearest != 0)
	b.uploadBytes(tex, data, img.W, img.H, false)
	e := &imageEntry{tex: tex, slot: b.addTexture(tex), volatile: volatile}
	b.images[k] = e
	b.imageOrder = append(b.imageOrder, k)
	if len(b.imageOrder) > b.maxTextures {
		b.evictImage()
	}
	return e.slot
}

func (b *Backend) evictImage() {
	if len(b.imageOrder) == 0 {
		return
	}
	k := b.imageOrder[0]
	b.imageOrder = b.imageOrder[1:]
	if e := b.images[k]; e != nil {
		delete(b.images, k)
		b.release(e.tex, e.slot)
	}
}

// drawMesh draws an indexed mesh, uploading its gpu texture on first use
// and on every update generation.
func (b *Backend) drawMesh(vtx []gpu.MeshVertex, idx []uint32, tex int, flags int, ox, oy float32) {
	if b.closed || len(vtx) == 0 || len(idx) < 3 {
		return
	}
	slot := BlankTexture
	if tex != 0 {
		if s := b.meshSlot(tex, flags); s >= 0 {
			slot = s
		}
	}
	b.batch.Mesh(vtx, idx, slot, ox, oy)
}

func (b *Backend) meshSlot(id, flags int) int {
	w, h, data, gen, ok := gpu.TextureData(id)
	if !ok || w <= 0 || h <= 0 || w > b.maxTex || h > b.maxTex {
		return -1
	}
	nearest := flags&gpu.MeshNearest != 0
	k := meshKey{id: id, nearest: nearest}
	if e := b.meshes[k]; e != nil {
		if e.gen != gen {
			b.uploadBytes(e.tex, PremultiplyRGBA(data), w, h, false)
			e.gen = gen
		}
		return e.slot
	}
	tex := b.newTexture(nearest)
	b.uploadBytes(tex, PremultiplyRGBA(data), w, h, false)
	e := &meshEntry{tex: tex, slot: b.addTexture(tex), gen: gen}
	b.meshes[k] = e
	b.meshOrder = append(b.meshOrder, k)
	if len(b.meshOrder) > b.maxTextures {
		b.evictMesh()
	}
	return e.slot
}

func (b *Backend) evictMesh() {
	if len(b.meshOrder) == 0 {
		return
	}
	k := b.meshOrder[0]
	b.meshOrder = b.meshOrder[1:]
	if e := b.meshes[k]; e != nil {
		delete(b.meshes, k)
		b.release(e.tex, e.slot)
	}
}

// pixmapPtr is the pixel slice identity for an uncached pixmap.
func pixmapPtr(img *gpu.Pixmap) uintptr {
	if len(img.PX) > 0 {
		return reflect.ValueOf(img.PX).Pointer()
	}
	return reflect.ValueOf(img.NV12).Pointer()
}

// drawText draws through the Canvas2D fallback: one cached texture per
// distinct (family, flags, size, text).
func (b *Backend) drawText(x, y float32, text string, size float32, rgba [4]float32) {
	if b.closed || text == "" || !(rgba[3] > 0) || !(size > 0) || !b.textCtx.Truthy() {
		return
	}
	k := textKey{family: b.batch.FontFamily(), flags: b.batch.FontFlags(), size: size, text: text}
	e := b.text.entries[k]
	if e == nil {
		e = b.makeText(k)
		if e == nil {
			return
		}
	}
	b.batch.TexturedQuad(
		[4]float32{x - textPad, y - e.baseline, e.w, e.h},
		[4]float32{0, 0, 1, 1}, rgba, e.slot)
}

// makeText rasterizes one string into a texture. measureText needs a font
// set on the canvas, and setting width/height resets the 2D state, so the
// font is set again after the resize.
func (b *Backend) makeText(k textKey) *textEntry {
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
	if cw < 1 || ch < 1 || cw > b.maxTex || ch > b.maxTex {
		return nil
	}
	c.Set("width", cw)
	c.Set("height", ch)
	ctx.Set("font", font)
	ctx.Set("textBaseline", "alphabetic")
	ctx.Set("textAlign", "left")
	ctx.Set("fillStyle", "#ffffff")
	ctx.Call("clearRect", 0, 0, cw, ch)
	ctx.Call("fillText", k.text, textPad, float64(textPad)+float64(up))
	tex := b.newTexture(false)
	b.gl.Call("pixelStorei", glUnpackFlipY, false)
	b.gl.Call("pixelStorei", glUnpackPremultiply, true)
	b.gl.Call("texImage2D", glTexture2D, 0, glRGBA, glRGBA, glUnsignedByte, c)
	b.gl.Call("pixelStorei", glUnpackPremultiply, false)
	e := &textEntry{
		tex: tex, slot: b.addTexture(tex),
		w: float32(cw), h: float32(ch),
		baseline: float32(textPad) + up,
	}
	b.text.entries[k] = e
	b.text.order = append(b.text.order, k)
	if len(b.text.order) > b.maxTextures {
		b.evictText()
	}
	return e
}

func (b *Backend) evictText() {
	if len(b.text.order) == 0 {
		return
	}
	k := b.text.order[0]
	b.text.order = b.text.order[1:]
	if e := b.text.entries[k]; e != nil {
		delete(b.text.entries, k)
		b.release(e.tex, e.slot)
	}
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
	b.text.entries = nil
	b.text.order = nil
	b.sink = &gpu.Sink{}
}

var _ gpu.Presenter = (*Backend)(nil)
