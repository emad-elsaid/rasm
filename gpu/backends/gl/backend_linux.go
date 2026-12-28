//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

// The native Linux GL presenter: headless EGL, offscreen FBO, readback.

package gl

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"runtime"
	"weak"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

// Backend is the native GL presenter of a gpu.Sink stream. It owns an EGL
// display, a GLES2 context and an RGBA8 offscreen target.
type Backend struct {
	targets       frame.Targets
	widgetContext uintptr
	closingWidget bool
	egl           *eglState
	gl            *glAPI

	batch frame.Builder

	prog      uint32
	vbo       uint32
	blank     uint32
	viewLoc   int32
	boxLoc    int32
	boxProg   uint32
	boxVAO    uint32
	boxView   int32
	maxTexDim int

	fb      uint32
	fbTex   uint32
	fw      int
	fh      int
	err     error
	drawErr error

	textures  []uint32
	freeSlots []int
	freeNext  []int
	pending   []uint32

	images    *frame.Cache[frame.ImageKey, *imageEntry]
	meshes    *frame.Cache[frame.MeshKey, *meshEntry]
	texts     *frame.Cache[frame.TextKey, *textEntry]
	textAvail bool

	atlas                 *frame.GlyphAtlas
	atlasPages            []atlasPage
	atlasSize, atlasBytes int

	sink   *gpu.FuncSink
	closed bool
	locked bool

	scissorOn  bool
	curScissor [4]int
	readBuf    []byte
	surfaceBuf []byte
	frameBuf   []byte
}

// New creates a headless GL backend. The frame size comes from
// Sink.BeginFrame; Config only presizes the offscreen target.
func New(rt *gpu.Runtime) (*Backend, error) {
	return NewWithConfig(Config{Runtime: rt})
}

// NewWithConfig creates a backend and locks the calling OS thread until
// Close, so New, Sink calls and Close must stay on one goroutine.
func NewWithConfig(cfg Config) (*Backend, error) {
	return newBackend(cfg, false)
}

func newBackend(cfg Config, debug bool) (*Backend, error) {
	if cfg.Runtime == nil {
		return nil, gpu.ErrNoRuntime
	}

	runtime.LockOSThread()

	egl, err := newEGLState(&cfg.Runtime.Displays, cfg.Display, cfg.Visual, debug)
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
		egl:       egl,
		gl:        gl,
		images:    frame.NewCache[frame.ImageKey, *imageEntry](cfg.MaxTextures),
		meshes:    frame.NewCache[frame.MeshKey, *meshEntry](cfg.MaxTextures),
		texts:     frame.NewCache[frame.TextKey, *textEntry](cfg.MaxTextures),
		textAvail: !cfg.NoText,
		atlasSize: cfg.AtlasSize, atlasBytes: cfg.AtlasBytes,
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

// Sink returns the callbacks to install with gpu.Raster.AttachSink.
func (b *Backend) Sink() gpu.Sink {
	return b.sink
}

// FrameSize returns the offscreen target size of the last frame.
func (b *Backend) FrameSize() (width, height int) {
	return b.fw, b.fh
}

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

	if err := b.egl.bindCurrent(); err != nil {
		b.err = err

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

	if err := b.frameError(); err != nil {
		return err
	}

	if err := b.egl.bindCurrent(); err != nil {
		b.err = err

		return err
	}

	b.blitSurface()

	if err := b.checkGL("draw before swap"); err != nil {
		return err
	}

	err := b.egl.swapPresents()
	if errors.Is(err, ErrContextLost) {
		b.err = err
	}

	return err
}

// ReadSurfacePixels blits the last frame into the window's back buffer and
// reads it back as top-down 0x00RRGGBB words, for hosts and live tests.
func (b *Backend) ReadSurfacePixels(dst []uint32) error {
	if b.closed || b.egl == nil || b.egl.winSurface == 0 {
		return ErrNoWindowSurface
	}

	if err := b.frameError(); err != nil {
		return err
	}

	sw, sh := b.egl.surfaceSize()
	if sw <= 0 || sh <= 0 || b.fw <= 0 || b.fh <= 0 {
		return ErrNoFrame
	}

	if len(dst) < sw*sh {
		return ErrShortBuffer
	}

	if err := b.egl.bindCurrent(); err != nil {
		return err
	}

	b.blitSurface()

	n := sw * sh * 4
	if len(b.surfaceBuf) < n {
		b.surfaceBuf = make([]byte, n)
	}

	raw := b.surfaceBuf[:n]
	b.gl.bindFramebuffer(glFramebuffer, 0)

	if err := b.checkGL("before window readback"); err != nil {
		return err
	}

	b.gl.readPixels(0, 0, frame.Int32(sw), frame.Int32(sh), glRGBA, glUnsignedByte, raw)

	if err := b.checkGL("read window pixels"); err != nil {
		return err
	}

	row := sw * 4
	for y := range sh {
		src := raw[(sh-1-y)*row : (sh-y)*row]

		out := dst[y*sw : (y+1)*sw]
		for x := range out {
			out[x] = uint32(src[4*x])<<16 | uint32(src[4*x+1])<<8 | uint32(src[4*x+2])
		}
	}

	return nil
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
		MaxTexture:    b.maxTexDim,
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

	if err := b.frameError(); err != nil {
		return err
	}

	raw, err := b.readRGBA()
	if err != nil {
		return err
	}

	row := b.fw * 4
	for y := range b.fh {
		src := raw[(b.fh-1-y)*row : (b.fh-y)*row]
		copy(dst[y*row:(y+1)*row], src)
	}

	return nil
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

	if err := b.frameError(); err != nil {
		return err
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
	for y := range b.fh {
		copy(flipped[y*row:(y+1)*row], raw[(b.fh-1-y)*row:(b.fh-y)*row])
	}

	for y := range b.fh {
		src := flipped[y*row : (y+1)*row]

		out := dst[y*b.fw : (y+1)*b.fw]
		for x := range out {
			out[x] = uint32(src[4*x])<<16 | uint32(src[4*x+1])<<8 | uint32(src[4*x+2])
		}
	}

	return nil
}

// SetVSync requests a swap interval of one or zero on the attached EGL window.
func (b *Backend) SetVSync(on bool) bool {
	if !b.SurfaceAttached() || b.egl.api.swapInterval == nil || b.egl.bindCurrent() != nil {
		return false
	}

	var interval int32

	if on {
		interval = 1
	}

	return b.egl.api.swapInterval(b.egl.display, interval) != 0
}

// Err checks the current frame for drawing failures on the owning thread.
func (b *Backend) Err() error {
	if err := b.frameError(); err != nil {
		return err
	}

	if b.closed || b.egl == nil {
		return ErrNoFrame
	}

	if err := b.egl.bindCurrent(); err != nil {
		return err
	}

	return b.checkGL("draw frame")
}

// Close releases the GL objects and the EGL context, then unlocks the
// creating OS thread; call it from the goroutine that created the backend. The Sink callbacks become no-ops.
func (b *Backend) Close() {
	b.dispose()

	if b.locked {
		runtime.UnlockOSThread()

		b.locked = false
	}
}

func (b *Backend) frameError() error {
	if b.err != nil {
		return b.err
	}

	return b.drawErr
}

// Keep the first GL failure until the next frame, even after glGetError clears it.
func (b *Backend) checkGL(what string) error {
	if code := b.gl.getError(); code != glNoError && b.drawErr == nil {
		b.drawErr = fmt.Errorf("gl: %s: 0x%04X", what, code)
	}

	return b.drawErr
}

// init builds the program, buffer and blank texture, then the fixed state.
func (b *Backend) init() error {
	gl := b.gl

	fragment := frame.RoundedFragmentShaderES
	if gl.drawArraysInstanced != 0 {
		fragment = frame.FragmentShaderES
	}

	prog, err := gl.buildProgram(frame.VertexShaderES, fragment)
	if err != nil {
		return err
	}

	b.prog = prog
	gl.useProgram(prog)
	gl.uniform1i(gl.getUniformLocation(prog, "u_tex"), 0)

	b.viewLoc = gl.getUniformLocation(prog, "u_view")
	b.boxLoc = gl.getUniformLocation(prog, "u_box[0]")
	gl.activeTexture(glTexture0)

	gl.genBuffers(1, &b.vbo)
	gl.bindBuffer(glArrayBuffer, b.vbo)

	if gl.drawArraysInstanced != 0 {
		if err := b.initBoxes(); err != nil {
			return err
		}
	}

	b.initVertices()
	gl.disable(glDepthTest)
	gl.disable(glCullFace)
	gl.enable(glBlend)
	gl.blendFunc(glOne, glOneMinusSrcAlpha)
	gl.blendEquation(glBlendFuncAdd)

	var maxTex int32

	gl.getIntegerv(glMaxTextureSize, &maxTex)

	b.maxTexDim = int(maxTex)
	b.blank = b.newTexture(true)

	return b.uploadRGBA(b.blank, []byte{255, 255, 255, 255}, 1, 1)
}

func (b *Backend) initVertices() {
	gl, prog := b.gl, b.prog
	loc := func(name string) int32 { return gl.getAttribLocation(prog, name) }
	pos, col, uv := loc("a_pos"), loc("a_col"), loc("a_uv")

	if pos >= 0 {
		gl.enableVertexAttribArray(uint32(pos))
		gl.floatAttribute(uint32(pos), 2, frame.VertexBytes, frame.PosOffset)
	}

	if col >= 0 {
		gl.enableVertexAttribArray(uint32(col))
		gl.floatAttribute(uint32(col), 4, frame.VertexBytes, frame.ColOffset)
	}

	if uv >= 0 {
		gl.enableVertexAttribArray(uint32(uv))
		gl.floatAttribute(uint32(uv), 2, frame.VertexBytes, frame.UVOffset)
	}
}

func (b *Backend) initBoxes() error {
	gl := b.gl

	prog, err := gl.buildProgram(frame.InstanceVertexShaderES, frame.InstanceFragmentShaderES)
	if err != nil {
		return err
	}

	b.boxProg = prog
	b.boxView = gl.getUniformLocation(prog, "u_view")
	gl.genVertexArrays(1, &b.boxVAO)
	gl.bindVertexArray(b.boxVAO)

	for i := range uint32(frame.RoundedVectors) {
		gl.enableVertexAttribArray(i)
		gl.vertexAttribDivisor(i, 1)
	}

	gl.bindVertexArray(0)

	return b.checkGL("rounded box attributes")
}

// initSink wires the Sink callbacks. The frame builder owns the untextured
// primitives; Image and Text are the presenter's.
func (b *Backend) initSink() {
	b.sink = &gpu.FuncSink{
		BeginFrameFunc:       b.beginFrame,
		ScissorFunc:          b.batch.Scissor,
		ClearRectFunc:        b.batch.Clear,
		TrianglesFunc:        b.batch.Triangles,
		BorrowTriangles:      true,
		LinesFunc:            b.batch.Lines,
		PointsFunc:           b.batch.Points,
		SetTextResourcesFunc: b.batch.SetTextResources,
		FontFunc:             b.batch.SetFont,
		ImageFunc:            b.drawImage,
		MeshFunc:             b.drawMesh,
		EndFrameFunc:         b.endFrame,
		SampleFunc:           b.sample,
	}
	b.targets.Bind(b.sink, &b.batch, &Device{b}, b.maxTexDim, true, b.newSurface)

	if b.boxProg != 0 {
		b.sink.RoundedRectFunc = b.batch.RoundedRect
	} else if b.boxLoc >= 0 {
		b.sink.RoundedRectFunc = b.batch.RoundedQuad
	}

	if b.textAvail {
		b.sink.TextFunc = b.drawText

		size := b.atlasSize

		if size <= 0 {
			size = frame.DefaultAtlasSize
		}

		b.atlas = frame.NewGlyphAtlasWithBudget(min(size, b.maxTexDim), b.atlasBytes)
	}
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
	gl.viewport(0, 0, frame.Int32(sw), frame.Int32(sh))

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

	var raw [len(v) * 4]byte

	for i, value := range v {
		binary.NativeEndian.PutUint32(raw[i*4:], math.Float32bits(value))
	}

	b.gl.bindBuffer(glArrayBuffer, b.vbo)
	b.gl.bufferData(glArrayBuffer, uintptr(len(raw)), raw[:], glDynamicDraw)
}

// beginFrame sizes the target, binds it and starts a frame builder.
func (b *Backend) beginFrame(w, h int) {
	if b.closed || w <= 0 || h <= 0 {
		return
	}

	if err := b.egl.bindCurrent(); err != nil {
		b.err = err

		return
	}

	b.drawErr = nil
	if b.atlas != nil && b.atlas.Stale(b.batch.TextResources()) {
		b.resetAtlas()
	}

	b.batch.Begin(w, h)
	b.resize(w, h)

	if b.err != nil {
		return
	}

	b.gl.bindFramebuffer(glFramebuffer, b.fb)
	b.gl.viewport(0, 0, frame.Int32(w), frame.Int32(h))
	b.gl.uniform2f(b.viewLoc, float32(w), float32(h))
	b.gl.disable(glScissorTest)

	b.scissorOn = false
	b.freeSlots = append(b.freeSlots, b.freeNext...)
	b.freeNext = b.freeNext[:0]
}

// endFrame uploads the vertex buffer once and replays the draw ranges.
func (b *Backend) endFrame() error {
	defer b.targets.End()

	if b.closed || b.err != nil {
		return b.Err()
	}

	if err := b.egl.bindCurrent(); err != nil {
		b.err = err

		return b.Err()
	}

	data, draws := b.batch.Data(), b.batch.Draws()

	if len(data) > 0 && len(draws) > 0 {
		b.gl.bindBuffer(glArrayBuffer, b.vbo)
		b.gl.bufferData(glArrayBuffer, uintptr(len(data)), data, glDynamicDraw)
	}

	b.gl.bindFramebuffer(glFramebuffer, b.fb)

	for _, d := range draws {
		b.setScissor(d.Scissor)

		switch d.Kind {
		case frame.DrawClear:
			b.gl.clearColor(d.Color[0], d.Color[1], d.Color[2], d.Color[3])
			b.gl.clear(glColorBufferBit)
		case frame.DrawRounded:
			b.gl.drawBoxes(b.boxProg, b.boxVAO, d, b.prog)
		case frame.DrawTriangles, frame.DrawLCD:
			if d.Rounded != 0 {
				b.gl.uniform4fv(b.boxLoc, frame.RoundedVectors, &b.batch.RoundedStyle(d.Rounded)[0][0])
			}

			if d.Kind == frame.DrawLCD {
				b.gl.blendColor(d.Color[0], d.Color[1], d.Color[2], 1)
				b.gl.blendFuncSeparate(glConstantColor, glOneMinusSrcColor, glOne, glOneMinusSrcAlpha)
			}

			tex := b.blank
			if d.Texture <= frame.TargetSlot {
				tex = frame.Sample[*surface](&b.targets, d.Texture).tex
			} else if d.Texture >= 0 && d.Texture < len(b.textures) {
				tex = b.textures[d.Texture]
			}

			b.gl.bindTexture(glTexture2D, tex)
			b.gl.drawArrays(glTriangles, frame.Int32(d.First), frame.Int32(d.Count))

			if d.Kind == frame.DrawLCD {
				b.gl.blendFunc(glOne, glOneMinusSrcAlpha)
			}
		}
	}

	b.gl.flush()
	b.deletePending()

	return b.Err()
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
	b.gl.scissor(frame.Int32(s[0]), frame.Int32(b.fh-s[1]-s[3]), frame.Int32(s[2]), frame.Int32(s[3]))
}

// resize recreates the RGBA8 offscreen texture and framebuffer.
func (b *Backend) resize(w, h int) {
	if !frame.TextureFits(w, h, b.maxTexDim) {
		b.err = fmt.Errorf("gl: unsupported target size %dx%d", w, h)

		return
	}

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
	if b.boxProg != 0 {
		gl.useProgram(b.boxProg)
		gl.uniform2f(b.boxView, float32(w), float32(h))
		gl.useProgram(b.prog)
	}

	gl.genTextures(1, &b.fbTex)
	gl.bindTexture(glTexture2D, b.fbTex)
	gl.texParameteri(glTexture2D, glTextureMinFilter, glNearest)
	gl.texParameteri(glTexture2D, glTextureMagFilter, glNearest)
	gl.texParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	gl.texParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
	gl.texImage2D(glTexture2D, 0, glRGBA, frame.Int32(w), frame.Int32(h), 0,
		glRGBA, glUnsignedByte, nil)

	gl.genFramebuffers(1, &b.fb)
	gl.bindFramebuffer(glFramebuffer, b.fb)
	gl.framebufferTexture2D(glFramebuffer, glColorAttachment0, glTexture2D, b.fbTex, 0)

	if status := gl.checkFramebufferStatus(glFramebuffer); status != glFramebufferDone {
		b.err = fmt.Errorf("%w: status 0x%04X at %dx%d", ErrNoFramebuffer, status, w, h)
	}
}

func (b *Backend) sample(x, y int) (uint32, bool) {
	if b.closed || b.frameError() != nil {
		return 0, false
	}

	if x < 0 || y < 0 || x >= b.fw || y >= b.fh {
		return 0, false
	}

	if b.egl.bindCurrent() != nil {
		return 0, false
	}

	var px [4]byte

	b.gl.bindFramebuffer(glFramebuffer, b.fb)
	b.gl.readPixels(frame.Int32(x), frame.Int32(b.fh-1-y), 1, 1, glRGBA, glUnsignedByte, px[:])

	return uint32(px[0])<<16 | uint32(px[1])<<8 | uint32(px[2]), b.checkGL("sample pixel") == nil
}

// readRGBA reads the FBO bottom-up into the scratch buffer.
func (b *Backend) readRGBA() ([]byte, error) {
	if err := b.egl.bindCurrent(); err != nil {
		return nil, err
	}

	n := b.fw * b.fh * 4
	if len(b.readBuf) < n {
		b.readBuf = make([]byte, n)
	}

	raw := b.readBuf[:n]
	b.gl.bindFramebuffer(glFramebuffer, b.fb)

	if err := b.checkGL("before frame readback"); err != nil {
		return nil, err
	}

	b.gl.readPixels(0, 0, frame.Int32(b.fw), frame.Int32(b.fh), glRGBA, glUnsignedByte, raw)

	if err := b.checkGL("read pixels"); err != nil {
		return nil, err
	}

	return raw, nil
}

// dispose frees GL and EGL objects without touching the thread lock.
func (b *Backend) dispose() {
	if b.closed {
		return
	}

	b.closed = true
	if b.egl != nil {
		_ = b.egl.bindCurrent() // delete this backend's names, not another's
	}

	if b.gl != nil {
		b.closingWidget = b.widgetContext != 0 && b.bindWidget() == nil
		b.targets.Close()

		b.closingWidget = false
		if b.widgetContext != 0 {
			_ = b.egl.bindCurrent()
			b.egl.api.destroyContext(b.egl.display, b.widgetContext)

			b.widgetContext = 0
		}

		b.deleteResources()
	}

	if b.egl != nil {
		b.egl.destroy()
	}

	b.textures = nil
	b.pending = nil
	b.images = nil
	b.meshes = nil
	b.texts = nil
	b.sink = &gpu.FuncSink{}
}

func (b *Backend) deleteResources() {
	for _, t := range b.textures {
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

	if b.boxVAO != 0 {
		b.gl.deleteVertexArrays(1, &b.boxVAO)
	}

	if b.boxProg != 0 {
		b.gl.deleteProgram(b.boxProg)
	}

	if b.vbo != 0 {
		b.gl.deleteBuffers(1, &b.vbo)
	}

	if b.prog != 0 {
		b.gl.deleteProgram(b.prog)
	}

	b.gl.close()
}

func (b *Backend) releaseWidget(fn func()) {
	if b.closingWidget {
		fn()
	} else if !b.closed && b.bindWidget() == nil {
		defer func() { _ = b.egl.bindCurrent() }()

		fn()
	}
}

func (b *Backend) bindWidget() error {
	e := b.egl
	if err := e.bindCurrent(); err != nil {
		return err
	}

	if b.widgetContext == 0 {
		attrs := []int32{eglContextClientVer, 2, eglNone}

		b.widgetContext = e.api.createContext(e.display, e.config, e.context, attrs)

		if b.widgetContext == 0 {
			return fmt.Errorf("gl: create widget context: %#x", e.api.getError())
		}
	}

	b.gl.finish()

	if e.api.makeCurrent(e.display, e.surface, e.surface, b.widgetContext) == 0 {
		return fmt.Errorf("gl: bind widget context: %#x", e.api.getError())
	}

	return nil
}

func (b *Backend) newSurface(w, h int) (frame.Surface, error) {
	if err := b.bindWidget(); err != nil {
		return nil, err
	}

	defer func() { _ = b.egl.bindCurrent() }()

	gl := b.gl
	s := &surface{b: b, tex: b.newTexture(false)}

	gl.texImage2D(glTexture2D, 0, glRGBA, frame.Int32(w), frame.Int32(h), 0, glRGBA, glUnsignedByte, nil)
	gl.bindTexture(glTexture2D, 0)
	gl.genFramebuffers(1, &s.fb)
	gl.bindFramebuffer(glFramebuffer, s.fb)
	gl.framebufferTexture2D(glFramebuffer, glColorAttachment0, glTexture2D, s.tex, 0)

	if status := gl.checkFramebufferStatus(glFramebuffer); status != glFramebufferDone || s.fb == 0 {
		s.destroy()

		return nil, fmt.Errorf("%w: widget framebuffer %#x", ErrNoFramebuffer, status)
	}

	return s, nil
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

// Preserve pending draw errors even when an upload caller falls back.
func (b *Backend) uploadError(what string, up func()) error {
	if err := b.checkGL("before texture upload"); err != nil {
		return err
	}

	up()

	return b.checkGL(what)
}

// uploadRGBA uploads top-down RGBA8 rows and keeps row 0 at v = 0.
func (b *Backend) uploadRGBA(tex uint32, data []byte, w, h int) error {
	if !frame.TextureFits(w, h, b.maxTexDim) || len(data) < w*h*4 {
		return fmt.Errorf("gl: texture data too short for %dx%d", w, h)
	}

	return b.uploadError("texImage2D", func() {
		b.gl.bindTexture(glTexture2D, tex)
		b.gl.texImage2D(glTexture2D, 0, glRGBA, frame.Int32(w), frame.Int32(h), 0,
			glRGBA, glUnsignedByte, data)
	})
}

// newUploaded creates a texture holding data, deleting it when the upload fails.
func (b *Backend) newUploaded(nearest bool, data []byte, w, h int) (uint32, error) {
	tex := b.newTexture(nearest)
	if err := b.uploadRGBA(tex, data, w, h); err != nil {
		b.gl.deleteTextures(1, &tex)

		return 0, err
	}

	return tex, nil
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

// deletePending frees the released textures once their frame is flushed.
func (b *Backend) deletePending() {
	for _, t := range b.pending {
		b.gl.deleteTextures(1, &t)
	}

	for _, s := range b.freeNext {
		b.textures[s] = 0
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

	uv, tint, ok := frame.ImageQuad(img, src, w, h, alpha)
	if !ok {
		return
	}

	slot := b.imageSlot(img, flags)
	if slot < 0 {
		return
	}

	b.batch.TexturedQuad([4]float32{x, y, w, h}, uv, tint, slot)
}

func (b *Backend) imageSlot(img *gpu.Pixmap, flags int) int {
	if !frame.TextureFits(img.W, img.H, b.maxTexDim) {
		return -1
	}

	volatile := img.Key == (gpu.PixmapKey{})
	nearest := flags&gpu.ImageNearest != 0
	k := frame.ImageKeyOf(img, nearest)

	if e, ok := b.images.Get(k); ok {
		return b.cachedImage(e, img, volatile)
	}

	data := frame.PixmapRGBA(img)
	if data == nil {
		return -1
	}

	tex, err := b.newUploaded(nearest, data, img.W, img.H)
	if err != nil {
		return -1
	}

	e := &imageEntry{tex: tex, slot: b.addTexture(tex)}
	if old, ok := b.images.Put(k, e); ok {
		b.release(old.tex, old.slot)
	}

	return e.slot
}

func (b *Backend) cachedImage(e *imageEntry, img *gpu.Pixmap, volatile bool) int {
	if volatile {
		data := frame.PixmapRGBA(img)
		if data == nil {
			return -1
		}

		if err := b.uploadRGBA(e.tex, data, img.W, img.H); err != nil {
			return -1
		}
	}

	return e.slot
}

// drawMesh draws an indexed mesh, uploading its gpu texture on first use
// and on every update generation.
func (b *Backend) drawMesh(vtx []gpu.MeshVertex, idx []uint32, tex *gpu.Texture, flags int, ox, oy float32) {
	if b.closed || b.frameError() != nil || len(vtx) == 0 || len(idx) < 3 {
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
		b.drawErr = fmt.Errorf("gl: %w", err)

		return -1
	}

	nearest := flags&gpu.MeshNearest != 0
	k := frame.MeshKey{ID: weak.Make(id), Nearest: nearest}

	if e, ok := b.meshes.Get(k); ok && e.gen == gen {
		return e.slot
	}

	tex, err := b.newUploaded(nearest, frame.PremultiplyRGBA(data), w, h)
	if err != nil {
		b.drawErr = err

		return -1
	}

	e := &meshEntry{tex: tex, slot: b.addTexture(tex), gen: gen}
	if old, ok := b.meshes.Put(k, e); ok {
		b.release(old.tex, old.slot)
	}

	return e.slot
}

// drawText draws a string from the per-glyph atlas, falling back to one
// whole-run mask texture when a glyph cannot be packed or the run cannot be
// split (underline).
func (b *Backend) drawText(x, y float32, text string, size float32, rgba [4]float32) {
	if b.closed || text == "" {
		return
	}

	if !(rgba[3] > 0) || !(size > 0) || !b.textAvail {
		return
	}

	if b.drawGlyphs(x, y, text, size, rgba) {
		return
	}

	k := b.batch.TextKey(text, size)
	e, _ := b.texts.Get(k)

	if e == nil {
		e = b.makeText(k)
		if e == nil {
			return
		}
	}

	// snap like the software pen so nearest sampling maps texels 1:1.
	qx := float32(math.Floor(float64(x)+0.5)) - float32(e.ox)
	qy := float32(math.Floor(float64(y)+0.5)) - float32(e.oy)
	b.batch.TextQuad([4]float32{qx, qy, float32(e.w), float32(e.h)}, rgba, e.slot)
}

// drawGlyphs draws one quad per glyph from the atlas; false means fall back.
func (b *Backend) drawGlyphs(x, y float32, text string, size float32, rgba [4]float32) bool {
	if b.atlas == nil {
		return false
	}

	return b.atlas.DrawGlyphs(&b.batch, x, y, text, size, rgba, b.ensureAtlasPage)
}

func (b *Backend) ensureAtlasPage(i int, p *frame.AtlasPage) int {
	for len(b.atlasPages) <= i {
		b.atlasPages = append(b.atlasPages, atlasPage{})
	}

	e := &b.atlasPages[i]
	if e.tex == 0 {
		tex, err := b.newUploaded(true, p.Pix, p.W, p.H)
		if err != nil {
			return -1
		}

		e.tex = tex
		e.slot = b.addTexture(tex)
		e.gen = p.Gen
		p.ClearDirty()

		return e.slot
	}

	if e.gen != p.Gen {
		if x, y, w, h, ok := p.DirtyRect(); ok {
			if b.uploadSubRGBA(e.tex, x, y, w, h, p.Pix, p.W*4) != nil {
				return -1
			}
		}

		e.gen = p.Gen
		p.ClearDirty()
	}

	return e.slot
}

// uploadSubRGBA replaces a rectangle of top-down RGBA8 rows.
func (b *Backend) uploadSubRGBA(tex uint32, x, y, w, h int, pix []byte, pitch int) error {
	if w <= 0 || h <= 0 || pitch < w*4 || len(pix) < (y+h)*pitch {
		return fmt.Errorf("gl: bad sub-texture rect %dx%d", w, h)
	}

	rect := make([]byte, w*h*4)
	for row := range h {
		copy(rect[row*w*4:(row+1)*w*4], pix[(y+row)*pitch+x*4:(y+row)*pitch+x*4+w*4])
	}

	return b.uploadError("texSubImage2D", func() {
		b.gl.bindTexture(glTexture2D, tex)
		b.gl.texSubImage2D(glTexture2D, 0, frame.Int32(x), frame.Int32(y), frame.Int32(w), frame.Int32(h),
			glRGBA, glUnsignedByte, rect)
	})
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

// makeText rasterizes one string with text.Resources.PrepareText and uploads its mask.
func (b *Backend) makeText(k frame.TextKey) *textEntry {
	run, _ := b.batch.TextResources().PrepareText(k.Family, k.Flags, k.Size, k.Text)
	_, w, h, ox, oy, ok := run.Mask()

	if !ok || !frame.TextureFits(w, h, b.maxTexDim) {
		return nil
	}

	tex, err := b.newUploaded(true, frame.TextRGBA(run), w, h)
	if err != nil {
		return nil
	}

	e := &textEntry{tex: tex, slot: b.addTexture(tex), w: w, h: h, ox: ox, oy: oy}
	if old, ok := b.texts.Put(k, e); ok {
		b.release(old.tex, old.slot)
	}

	return e
}
