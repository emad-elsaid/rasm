//go:build linux && !js

// The native Linux GL presenter: headless EGL, offscreen FBO, readback.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gl

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/webgl"
)

// glVertexBytes is the shared interleaved vertex stride: 8 float32
// (x, y, r, g, b, a, u, v), as webgl/batch.go lays it out.
const glVertexBytes = 8 * 4

// Backend is the native GL presenter of a gpu.Sink stream. It owns an EGL
// display, a GLES2 context and an RGBA8 offscreen target.
type Backend struct {
	egl *eglState
	gl  *glAPI

	batch webgl.Builder

	prog    uint32
	vbo     uint32
	blank   uint32
	viewLoc int32
	maxTex  int

	fb    uint32
	fbTex uint32
	fw    int
	fh    int
	err   error

	textures  []uint32
	freeSlots []int
	freeNext  []int
	pending   []uint32

	images     map[imageKey]*imageEntry
	imageOrder []imageKey

	meshes    map[meshKey]*meshEntry
	meshOrder []meshKey

	texts     map[textKey]*textEntry
	textOrder []textKey
	textAvail bool

	atlas      *webgl.GlyphAtlas
	atlasPages []atlasPage
	atlasGen   uint
	atlasSize  int

	maxTextures int
	sink        gpu.Sink
	caps        gpu.Capabilities
	closed      bool
	locked      bool

	scissorOn  bool
	curScissor [4]int
	readBuf    []byte
	surfaceBuf []byte
	frameBuf   []byte
}

type imageKey struct {
	key    uint64
	ptr    uintptr
	w, h   int
	format gpu.PixmapFormat
}

type imageEntry struct {
	tex      uint32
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
	tex  uint32
	slot int
	gen  uint32
}

// atlasPage is one uploaded glyph-atlas page and the generation it holds.
type atlasPage struct {
	tex  uint32
	slot int
	gen  uint32
}

type textEntry struct {
	tex  uint32
	slot int
	w, h int
	ox   int
	oy   int
}

// New creates a headless GL backend. The frame size comes from
// Sink.BeginFrame; Config only presizes the offscreen target.
func New() (*Backend, error) { return NewWithConfig(Config{}) }

// NewWithConfig creates a backend and locks the calling OS thread until
// Close, so New, Sink calls and Close must stay on one goroutine.
func NewWithConfig(cfg Config) (*Backend, error) {
	runtime.LockOSThread()
	if cfg.MaxTextures <= 0 {
		cfg.MaxTextures = defaultMaxTextures
	}
	egl, err := newEGLState(cfg.Display, cfg.Visual)
	if err != nil {
		runtime.UnlockOSThread()
		return nil, err
	}
	gl, err := loadGL(egl.api.getProcAddress)
	if err != nil {
		egl.destroy()
		runtime.UnlockOSThread()
		return nil, err
	}
	b := &Backend{
		egl:         egl,
		gl:          gl,
		images:      map[imageKey]*imageEntry{},
		meshes:      map[meshKey]*meshEntry{},
		texts:       map[textKey]*textEntry{},
		textAvail:   !cfg.NoText,
		maxTextures: cfg.MaxTextures,
		atlasSize:   cfg.AtlasSize,
	}
	if err := b.init(); err != nil {
		b.dispose()
		runtime.UnlockOSThread()
		return nil, err
	}
	if cfg.Width > 0 && cfg.Height > 0 {
		b.resize(cfg.Width, cfg.Height)
		if b.err != nil {
			err := b.err
			b.dispose()
			runtime.UnlockOSThread()
			return nil, err
		}
	}
	b.initSink()
	b.locked = true
	return b, nil
}

// init builds the program, buffer and blank texture, then the fixed state.
func (b *Backend) init() error {
	gl := b.gl
	prog, err := gl.buildProgram()
	if err != nil {
		return err
	}
	b.prog = prog
	gl.useProgram(prog)
	gl.uniform1i(gl.getUniformLocation(prog, "u_tex"), 0)
	b.viewLoc = gl.getUniformLocation(prog, "u_view")
	gl.activeTexture(glTexture0)

	gl.genBuffers(1, &b.vbo)
	gl.bindBuffer(glArrayBuffer, b.vbo)
	loc := func(name string) int32 { return gl.getAttribLocation(prog, name) }
	pos, col, uv := loc("a_pos"), loc("a_col"), loc("a_uv")
	if pos >= 0 {
		gl.enableVertexAttribArray(uint32(pos))
		gl.vertexAttribPointer(uint32(pos), 2, glFloat, 0, glVertexBytes, 0)
	}
	if col >= 0 {
		gl.enableVertexAttribArray(uint32(col))
		gl.vertexAttribPointer(uint32(col), 4, glFloat, 0, glVertexBytes, 8)
	}
	if uv >= 0 {
		gl.enableVertexAttribArray(uint32(uv))
		gl.vertexAttribPointer(uint32(uv), 2, glFloat, 0, glVertexBytes, 24)
	}

	gl.disable(glDepthTest)
	gl.disable(glCullFace)
	gl.enable(glBlend)
	gl.blendFunc(glOne, glOneMinusSrcAlpha)
	gl.blendEquation(glBlendFuncAdd)

	var maxTex int32
	gl.getIntegerv(glMaxTextureSize, &maxTex)
	b.maxTex = int(maxTex)

	b.blank = b.newTexture(true)
	b.uploadRGBA(b.blank, []byte{255, 255, 255, 255}, 1, 1)
	return nil
}

// initSink wires the Sink callbacks. The frame builder owns the untextured
// primitives; Image and Text are the presenter's.
func (b *Backend) initSink() {
	b.sink = gpu.Sink{
		BeginFrame: b.beginFrame,
		Scissor:    b.batch.Scissor,
		ClearRect:  b.batch.Clear,
		Triangles:  b.batch.Triangles,
		Lines:      b.batch.Lines,
		Points:     b.batch.Points,
		Font:       b.batch.SetFont,
		Image:      b.drawImage,
		Mesh:       b.drawMesh,
		EndFrame:   b.endFrame,
	}
	if b.textAvail {
		b.sink.Text = b.drawText
		size := b.atlasSize
		if size <= 0 {
			size = webgl.DefaultAtlasSize
		}
		b.atlas = webgl.NewGlyphAtlas(min(size, b.maxTex))
		b.atlasGen = gpu.TextGeneration()
	}
	b.caps = gpu.Capabilities{
		Text: b.textAvail, Images: true, Lines: true, Points: true, Triangles: true,
	}
}

// Sink returns the callbacks to install with gpu.Raster.AttachSink.
func (b *Backend) Sink() *gpu.Sink { return &b.sink }

// Capabilities reports the callbacks this backend consumes.
func (b *Backend) Capabilities() gpu.Capabilities { return b.caps }

// FrameSize returns the offscreen target size of the last frame.
func (b *Backend) FrameSize() (int, int) { return b.fw, b.fh }

// AttachWindow creates an EGL window surface for an X11 window and makes it
// current, so Present and ReadSurfacePixels reach the window. display is the
// Xlib Display* the backend was created with (Config.Display); the window id
// is valid on that display. w and h are the initial surface size (a window
// surface tracks later ConfigureNotify sizes on its own).
func (b *Backend) AttachWindow(display uintptr, window uint32, w, h int) error {
	if b.closed || b.egl == nil {
		return ErrNoWindowSurface
	}
	return b.egl.attachWindow(display, window, w, h)
}

// Detach destroys the window surface and makes the offscreen target current
// again. Sink frames keep rendering to the framebuffer.
func (b *Backend) Detach() {
	if b.egl == nil {
		return
	}
	b.egl.detachWindow()
	if b.gl != nil && b.fb != 0 {
		b.gl.bindFramebuffer(glFramebuffer, b.fb)
	}
}

// SurfaceAttached reports whether a window surface is current.
func (b *Backend) SurfaceAttached() bool {
	return b.egl != nil && b.egl.winSurface != 0
}

// Present draws the last frame's texture into the window's back buffer with
// a full-screen quad (GLES2 has no glBlitFramebuffer) and swaps it in.
func (b *Backend) Present() error {
	if b.closed || b.egl == nil || b.egl.winSurface == 0 {
		return ErrNoWindowSurface
	}
	if b.fw <= 0 || b.fh <= 0 || b.fbTex == 0 {
		return ErrNoFrame
	}
	if b.err != nil {
		return b.err
	}
	b.blitSurface()
	return b.egl.swapPresents()
}

// blitSurface clears the window's back buffer and draws the frame texture
// 1:1 at the top-left, flipped so row 0 is the top.
func (b *Backend) blitSurface() {
	sw, sh := b.egl.surfaceSize()
	if sw <= 0 || sh <= 0 {
		sw, sh = b.fw, b.fh
	}
	gl := b.gl
	gl.bindFramebuffer(glFramebuffer, 0)
	gl.viewport(0, 0, int32(sw), int32(sh))
	if b.scissorOn {
		gl.disable(glScissorTest)
		b.scissorOn = false
	}
	gl.clearColor(0, 0, 0, 1)
	gl.clear(glColorBufferBit)
	gl.useProgram(b.prog)
	gl.uniform2f(b.viewLoc, float32(sw), float32(sh))
	gl.activeTexture(glTexture0)
	gl.bindTexture(glTexture2D, b.fbTex)
	b.uploadPresentQuad(float32(b.fw), float32(b.fh))
	gl.drawArrays(glTriangles, 0, 6)
	gl.flush()
}

// uploadPresentQuad loads the blit quad: a_pos pixels, white, uv with v
// flipped so the framebuffer's top row shows the frame's top row.
func (b *Backend) uploadPresentQuad(w, h float32) {
	v := [6 * 8]float32{
		0, 0, 1, 1, 1, 1, 0, 1,
		w, 0, 1, 1, 1, 1, 1, 1,
		w, h, 1, 1, 1, 1, 1, 0,
		0, 0, 1, 1, 1, 1, 0, 1,
		w, h, 1, 1, 1, 1, 1, 0,
		0, h, 1, 1, 1, 1, 0, 0,
	}
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), len(v)*4)
	b.gl.bindBuffer(glArrayBuffer, b.vbo)
	b.gl.bufferData(glArrayBuffer, uintptr(len(raw)), raw, glDynamicDraw)
}

// ReadSurfacePixels blits the last frame into the window's back buffer and
// reads it back as top-down 0x00RRGGBB words, for hosts and live tests.
func (b *Backend) ReadSurfacePixels(dst []uint32) error {
	if b.closed || b.egl == nil || b.egl.winSurface == 0 {
		return ErrNoWindowSurface
	}
	sw, sh := b.egl.surfaceSize()
	if sw <= 0 || sh <= 0 || b.fw <= 0 || b.fh <= 0 {
		return ErrNoFrame
	}
	if len(dst) < sw*sh {
		return ErrShortBuffer
	}
	b.blitSurface()
	n := sw * sh * 4
	if len(b.surfaceBuf) < n {
		b.surfaceBuf = make([]byte, n)
	}
	raw := b.surfaceBuf[:n]
	b.gl.bindFramebuffer(glFramebuffer, 0)
	for i := 0; i < 4 && b.gl.getError() != glNoError; i++ {
		// drain stale errors so the readback check below is meaningful
	}
	b.gl.readPixels(0, 0, int32(sw), int32(sh), glRGBA, glUnsignedByte, raw)
	if code := b.gl.getError(); code != glNoError {
		return fmt.Errorf("gl: read window pixels: 0x%04X", code)
	}
	row := sw * 4
	for y := 0; y < sh; y++ {
		src := raw[(sh-1-y)*row : (sh-y)*row]
		out := dst[y*sw : (y+1)*sw]
		for x := range out {
			out[x] = uint32(src[4*x])<<16 | uint32(src[4*x+1])<<8 | uint32(src[4*x+2])
		}
	}
	return nil
}

var _ gpu.Backend = (*Backend)(nil)
var _ gpu.Presenter = (*Backend)(nil)

// beginFrame sizes the target, binds it and starts a frame builder.
func (b *Backend) beginFrame(w, h int) {
	if b.closed || w <= 0 || h <= 0 {
		return
	}
	b.batch.Begin(w, h)
	b.resize(w, h)
	if b.err != nil {
		return
	}
	b.gl.bindFramebuffer(glFramebuffer, b.fb)
	b.gl.viewport(0, 0, int32(w), int32(h))
	b.gl.uniform2f(b.viewLoc, float32(w), float32(h))
	b.gl.disable(glScissorTest)
	b.scissorOn = false
	b.freeSlots = append(b.freeSlots, b.freeNext...)
	b.freeNext = b.freeNext[:0]
}

// endFrame uploads the vertex buffer once and replays the draw ranges.
func (b *Backend) endFrame() {
	if b.closed || b.err != nil {
		return
	}
	data := b.batch.Data()
	draws := b.batch.Draws()
	if len(data) > 0 && len(draws) > 0 {
		b.gl.bindBuffer(glArrayBuffer, b.vbo)
		b.gl.bufferData(glArrayBuffer, uintptr(len(data)), data, glDynamicDraw)
	}
	b.gl.bindFramebuffer(glFramebuffer, b.fb)
	for _, d := range draws {
		b.setScissor(d.Scissor)
		switch d.Kind {
		case webgl.DrawClear:
			b.gl.clearColor(d.Color[0], d.Color[1], d.Color[2], d.Color[3])
			b.gl.clear(glColorBufferBit)
		case webgl.DrawTriangles:
			tex := b.blank
			if d.Texture >= 0 && d.Texture < len(b.textures) {
				tex = b.textures[d.Texture]
			}
			b.gl.bindTexture(glTexture2D, tex)
			b.gl.drawArrays(glTriangles, int32(d.First), int32(d.Count))
		}
	}
	b.gl.flush()
	for _, t := range b.pending {
		b.gl.deleteTextures(1, &t)
	}
	b.pending = b.pending[:0]
}

// setScissor applies a draw's clip in GL's bottom-left coordinates.
func (b *Backend) setScissor(s [4]int) {
	if s[2] <= 0 || s[3] <= 0 {
		if b.scissorOn {
			b.gl.disable(glScissorTest)
			b.scissorOn = false
		}
		return
	}
	if b.scissorOn && b.curScissor == s {
		return
	}
	if !b.scissorOn {
		b.gl.enable(glScissorTest)
		b.scissorOn = true
	}
	b.curScissor = s
	b.gl.scissor(int32(s[0]), int32(b.fh-s[1]-s[3]), int32(s[2]), int32(s[3]))
}

// resize recreates the RGBA8 offscreen texture and framebuffer.
func (b *Backend) resize(w, h int) {
	if b.fb != 0 && b.fw == w && b.fh == h {
		return
	}
	gl := b.gl
	if b.fb != 0 {
		gl.deleteFramebuffers(1, &b.fb)
		b.fb = 0
	}
	if b.fbTex != 0 {
		gl.deleteTextures(1, &b.fbTex)
		b.fbTex = 0
	}
	b.fw, b.fh = w, h
	gl.genTextures(1, &b.fbTex)
	gl.bindTexture(glTexture2D, b.fbTex)
	gl.texParameteri(glTexture2D, glTextureMinFilter, glNearest)
	gl.texParameteri(glTexture2D, glTextureMagFilter, glNearest)
	gl.texParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	gl.texParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
	gl.texImage2D(glTexture2D, 0, glRGBA, int32(w), int32(h), 0,
		glRGBA, glUnsignedByte, nil)
	gl.genFramebuffers(1, &b.fb)
	gl.bindFramebuffer(glFramebuffer, b.fb)
	gl.framebufferTexture2D(glFramebuffer, glColorAttachment0, glTexture2D, b.fbTex, 0)
	if status := gl.checkFramebufferStatus(glFramebuffer); status != glFramebufferDone {
		b.err = fmt.Errorf("%w: status 0x%04X at %dx%d", ErrNoFramebuffer, status, w, h)
	}
}

// newTexture creates a texture with clamped, filtered sampling.
func (b *Backend) newTexture(nearest bool) uint32 {
	filter := int32(glLinear)
	if nearest {
		filter = glNearest
	}
	var t uint32
	b.gl.genTextures(1, &t)
	b.gl.bindTexture(glTexture2D, t)
	b.gl.texParameteri(glTexture2D, glTextureMinFilter, filter)
	b.gl.texParameteri(glTexture2D, glTextureMagFilter, filter)
	b.gl.texParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	b.gl.texParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
	return t
}

// uploadRGBA uploads top-down RGBA8 rows and keeps row 0 at v = 0.
func (b *Backend) uploadRGBA(tex uint32, data []byte, w, h int) {
	if len(data) < w*h*4 || w <= 0 || h <= 0 {
		return
	}
	b.gl.bindTexture(glTexture2D, tex)
	b.gl.texImage2D(glTexture2D, 0, glRGBA, int32(w), int32(h), 0,
		glRGBA, glUnsignedByte, data)
}

// addTexture records a texture and returns its draw slot.
func (b *Backend) addTexture(t uint32) int {
	if n := len(b.freeSlots); n > 0 {
		s := b.freeSlots[n-1]
		b.freeSlots = b.freeSlots[:n-1]
		b.textures[s] = t
		return s
	}
	b.textures = append(b.textures, t)
	return len(b.textures) - 1
}

// release keeps evicted textures alive until the current frame is flushed.
func (b *Backend) release(t uint32, slot int) {
	b.pending = append(b.pending, t)
	b.freeNext = append(b.freeNext, slot)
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
	// straight white: the builder premultiplies once, as software does.
	c := [4]float32{1, 1, 1, alpha}
	b.batch.TexturedQuad([4]float32{x, y, w, h}, imageUV(img.W, img.H, src), c, slot)
}

func (b *Backend) imageSlot(img *gpu.Pixmap, flags int) int {
	volatile := img.Key == 0
	k := imageKey{w: img.W, h: img.H, format: img.Format}
	if volatile {
		k.ptr = pixmapPtr(img)
	} else {
		k.key = img.Key
	}
	if e := b.images[k]; e != nil {
		if volatile {
			if data := pixmapRGBA(img); data != nil {
				b.uploadRGBA(e.tex, data, img.W, img.H)
			}
		}
		return e.slot
	}
	data := pixmapRGBA(img)
	if data == nil {
		return -1
	}
	tex := b.newTexture(flags&gpu.ImageNearest != 0)
	b.uploadRGBA(tex, data, img.W, img.H)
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
	slot := webgl.BlankTexture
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
			b.uploadRGBA(e.tex, webgl.PremultiplyRGBA(data), w, h)
			e.gen = gen
		}
		return e.slot
	}
	tex := b.newTexture(nearest)
	b.uploadRGBA(tex, webgl.PremultiplyRGBA(data), w, h)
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
		return uintptr(unsafe.Pointer(unsafe.SliceData(img.PX)))
	}
	if len(img.NV12) > 0 {
		return uintptr(unsafe.Pointer(unsafe.SliceData(img.NV12)))
	}
	return 0
}

// imageUV maps a source pixel rect of a w x h pixmap to normalized texture
// coordinates; a nil or empty rect is the whole image.
func imageUV(w, h int, src *[4]float32) [4]float32 {
	whole := [4]float32{0, 0, 1, 1}
	if w <= 0 || h <= 0 || src == nil {
		return whole
	}
	sx := min(max(src[0], 0), float32(w))
	sy := min(max(src[1], 0), float32(h))
	sw := min(max(src[2], 0), float32(w)-sx)
	sh := min(max(src[3], 0), float32(h)-sy)
	if sw <= 0 || sh <= 0 {
		return whole
	}
	return [4]float32{
		sx / float32(w), sy / float32(h),
		(sx + sw) / float32(w), (sy + sh) / float32(h),
	}
}

// pixmapRGBA converts a pixmap to premultiplied RGBA8 rows for upload,
// converting NV12 on the CPU exactly as drawing does.
func pixmapRGBA(img *gpu.Pixmap) []byte {
	if img == nil || img.W <= 0 || img.H <= 0 {
		return nil
	}
	n := img.W * img.H
	if img.Format == gpu.PixmapARGB {
		if len(img.PX) < n {
			return nil
		}
	} else if len(img.NV12) < n*3/2 {
		return nil
	}
	words := make([]uint32, n)
	gpu.PixmapRead(img, 0, img.H, words)
	out := make([]byte, n*4)
	for i, v := range words {
		out[4*i+0] = byte(v >> 16)
		out[4*i+1] = byte(v >> 8)
		out[4*i+2] = byte(v)
		out[4*i+3] = byte(v >> 24)
	}
	return out
}

// drawText draws a string from the per-glyph atlas, falling back to one
// whole-run mask texture when a glyph cannot be packed or the run cannot be
// split (underline).
func (b *Backend) drawText(x, y float32, text string, size float32, rgba [4]float32) {
	if b.closed || text == "" || !(rgba[3] > 0) || !(size > 0) || !b.textAvail {
		return
	}
	if b.drawGlyphs(x, y, text, size, rgba) {
		return
	}
	k := textKey{family: b.batch.FontFamily(), flags: b.batch.FontFlags(), size: size, text: text}
	e := b.texts[k]
	if e == nil {
		e = b.makeText(k)
		if e == nil {
			return
		}
	}
	// snap like the software pen so nearest sampling maps texels 1:1.
	qx := float32(math.Floor(float64(x)+0.5)) - float32(e.ox)
	qy := float32(math.Floor(float64(y)+0.5)) - float32(e.oy)
	b.batch.TexturedQuad(
		[4]float32{qx, qy, float32(e.w), float32(e.h)},
		[4]float32{0, 0, 1, 1}, rgba, e.slot)
}

// drawGlyphs draws one quad per glyph from the atlas; false means fall back.
func (b *Backend) drawGlyphs(x, y float32, text string, size float32, rgba [4]float32) bool {
	if b.atlas == nil {
		return false
	}
	if gen := gpu.TextGeneration(); gen != b.atlasGen {
		b.resetAtlas()
		b.atlasGen = gen
	}
	family, flags := b.batch.FontFamily(), b.batch.FontFlags()
	run, _ := gpu.PrepareText(family, flags, size, text)
	if run == nil {
		return false
	}
	glyphs := run.Glyphs()
	if len(glyphs) == 0 {
		return false
	}
	entries := make([]webgl.AtlasEntry, len(glyphs))
	for i, g := range glyphs {
		k := webgl.GlyphKey{Family: family, Flags: flags, Size: size, R: g.R, Phase: g.Phase}
		e, ok := b.atlas.Lookup(k)
		if !ok {
			e, ok = b.atlas.Add(k, g.Mask, g.W, g.H)
			if !ok {
				return false
			}
		}
		entries[i] = e
	}
	slots := make([]int, len(b.atlas.Pages))
	for i, p := range b.atlas.Pages {
		slot := b.ensureAtlasPage(i, p)
		if slot < 0 {
			return false
		}
		slots[i] = slot
	}
	ox, oy := run.Origin()
	qx := float32(math.Floor(float64(x)+0.5)) - float32(ox)
	qy := float32(math.Floor(float64(y)+0.5)) - float32(oy)
	for i, g := range glyphs {
		b.batch.TexturedQuad(
			[4]float32{qx + float32(g.X), qy + float32(g.Y), float32(g.W), float32(g.H)},
			b.atlas.UV(entries[i]), rgba, slots[entries[i].Page])
	}
	return true
}

func (b *Backend) ensureAtlasPage(i int, p *webgl.AtlasPage) int {
	for len(b.atlasPages) <= i {
		b.atlasPages = append(b.atlasPages, atlasPage{})
	}
	e := &b.atlasPages[i]
	if e.tex == 0 {
		e.tex = b.newTexture(true)
		e.slot = b.addTexture(e.tex)
		b.uploadRGBA(e.tex, p.Pix, p.W, p.H)
		e.gen = p.Gen
		p.ClearDirty()
		return e.slot
	}
	if e.gen != p.Gen {
		if x, y, w, h, ok := p.DirtyRect(); ok {
			b.uploadSubRGBA(e.tex, x, y, w, h, p.Pix, p.W*4)
		}
		e.gen = p.Gen
		p.ClearDirty()
	}
	return e.slot
}

// uploadSubRGBA replaces a rectangle of top-down RGBA8 rows.
func (b *Backend) uploadSubRGBA(tex uint32, x, y, w, h int, pix []byte, pitch int) {
	if w <= 0 || h <= 0 || pitch < w*4 || len(pix) < (y+h)*pitch {
		return
	}
	rect := make([]byte, w*h*4)
	for row := 0; row < h; row++ {
		copy(rect[row*w*4:(row+1)*w*4], pix[(y+row)*pitch+x*4:(y+row)*pitch+x*4+w*4])
	}
	b.gl.bindTexture(glTexture2D, tex)
	b.gl.texSubImage2D(glTexture2D, 0, int32(x), int32(y), int32(w), int32(h),
		glRGBA, glUnsignedByte, rect)
}

// resetAtlas drops the pages after the frame that may still draw them.
func (b *Backend) resetAtlas() {
	for _, e := range b.atlasPages {
		if e.tex != 0 {
			b.release(e.tex, e.slot)
		}
	}
	b.atlasPages = nil
	b.atlas.Reset()
}

// makeText rasterizes one string with gpu.PrepareText and uploads its mask.
func (b *Backend) makeText(k textKey) *textEntry {
	run, _ := gpu.PrepareText(k.family, k.flags, k.size, k.text)
	mask, w, h, ox, oy, ok := run.Mask()
	if !ok || w <= 0 || h <= 0 || w > b.maxTex || h > b.maxTex {
		return nil
	}
	data := make([]byte, w*h*4)
	for i, cov := range mask {
		data[4*i+0] = cov
		data[4*i+1] = cov
		data[4*i+2] = cov
		data[4*i+3] = cov
	}
	tex := b.newTexture(true)
	b.uploadRGBA(tex, data, w, h)
	e := &textEntry{tex: tex, slot: b.addTexture(tex), w: w, h: h, ox: ox, oy: oy}
	b.texts[k] = e
	b.textOrder = append(b.textOrder, k)
	if len(b.textOrder) > b.maxTextures {
		b.evictText()
	}
	return e
}

func (b *Backend) evictText() {
	if len(b.textOrder) == 0 {
		return
	}
	k := b.textOrder[0]
	b.textOrder = b.textOrder[1:]
	if e := b.texts[k]; e != nil {
		delete(b.texts, k)
		b.release(e.tex, e.slot)
	}
}

// Info returns the live context's identity.
func (b *Backend) Info() Info {
	return Info{
		Platform:      b.egl.platform,
		EGLVendor:     b.egl.vendor,
		EGLVersion:    b.egl.version,
		EGLClientAPIs: b.egl.clientAPI,
		GLVersion:     b.gl.glString(glVersionString),
		GLRenderer:    b.gl.glString(glRendererString),
		MaxTexture:    b.maxTex,
	}
}

// ReadPixels copies the last frame into dst as top-down premultiplied RGBA8.
// The frame is read with its bottom-left origin, so rows are flipped here.
func (b *Backend) ReadPixels(dst []byte) error {
	if b.fw <= 0 || b.fh <= 0 {
		return ErrNoFrame
	}
	n := b.fw * b.fh * 4
	if len(dst) < n {
		return ErrShortBuffer
	}
	if b.err != nil {
		return b.err
	}
	raw, err := b.readRGBA()
	if err != nil {
		return err
	}
	row := b.fw * 4
	for y := 0; y < b.fh; y++ {
		src := raw[(b.fh-1-y)*row : (b.fh-y)*row]
		copy(dst[y*row:(y+1)*row], src)
	}
	return nil
}

// readRGBA reads the FBO bottom-up into the scratch buffer.
func (b *Backend) readRGBA() ([]byte, error) {
	n := b.fw * b.fh * 4
	if len(b.readBuf) < n {
		b.readBuf = make([]byte, n)
	}
	raw := b.readBuf[:n]
	b.gl.bindFramebuffer(glFramebuffer, b.fb)
	for i := 0; i < 4 && b.gl.getError() != glNoError; i++ {
		// drain stale errors so the readback check below is meaningful
	}
	b.gl.readPixels(0, 0, int32(b.fw), int32(b.fh), glRGBA, glUnsignedByte, raw)
	if code := b.gl.getError(); code != glNoError {
		return nil, fmt.Errorf("gl: read pixels: 0x%04X", code)
	}
	return raw, nil
}

// ReadFrame copies the last frame into dst as top-down 0x00RRGGBB words,
// matching Raster.Pixels in its default opaque mode.
func (b *Backend) ReadFrame(dst []uint32) error {
	if b.fw <= 0 || b.fh <= 0 {
		return ErrNoFrame
	}
	if len(dst) < b.fw*b.fh {
		return ErrShortBuffer
	}
	if b.err != nil {
		return b.err
	}
	raw, err := b.readRGBA()
	if err != nil {
		return err
	}
	n := b.fw * b.fh * 4
	if len(b.frameBuf) < n {
		b.frameBuf = make([]byte, n)
	}
	flipped := b.frameBuf[:n]
	row := b.fw * 4
	for y := 0; y < b.fh; y++ {
		copy(flipped[y*row:(y+1)*row], raw[(b.fh-1-y)*row:(b.fh-y)*row])
	}
	for y := 0; y < b.fh; y++ {
		src := flipped[y*row : (y+1)*row]
		out := dst[y*b.fw : (y+1)*b.fw]
		for x := range out {
			out[x] = uint32(src[4*x])<<16 | uint32(src[4*x+1])<<8 | uint32(src[4*x+2])
		}
	}
	return nil
}

// Close releases the GL objects and the EGL context, then unlocks the
// creating OS thread. The Sink callbacks become no-ops.
func (b *Backend) Close() {
	b.dispose()
	if b.locked {
		runtime.UnlockOSThread()
		b.locked = false
	}
}

// dispose frees GL and EGL objects without touching the thread lock.
func (b *Backend) dispose() {
	if b.closed {
		return
	}
	b.closed = true
	if b.gl != nil {
		for _, t := range b.textures {
			b.gl.deleteTextures(1, &t)
		}
		for _, t := range b.pending {
			b.gl.deleteTextures(1, &t)
		}
		if b.blank != 0 {
			b.gl.deleteTextures(1, &b.blank)
		}
		if b.fb != 0 {
			b.gl.deleteFramebuffers(1, &b.fb)
		}
		if b.fbTex != 0 {
			b.gl.deleteTextures(1, &b.fbTex)
		}
		if b.vbo != 0 {
			b.gl.deleteBuffers(1, &b.vbo)
		}
		if b.prog != 0 {
			b.gl.deleteProgram(b.prog)
		}
		b.gl.close()
	}
	if b.egl != nil {
		b.egl.destroy()
	}
	b.textures = nil
	b.pending = nil
	b.images = nil
	b.meshes = nil
	b.texts = nil
	b.sink = gpu.Sink{}
}
