// SPDX-License-Identifier: GPL-3.0-or-later

//go:build linux && !android && !js

package gpu

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	shaderEGLEmpty          = 0x3038
	shaderEGLPbuffer        = 0x0001
	shaderEGLOpenGLES       = 0x0004
	shaderEGLSurfaceType    = 0x3033
	shaderEGLRenderableType = 0x3040
	shaderEGLRedSize        = 0x3024
	shaderEGLGreenSize      = 0x3023
	shaderEGLBlueSize       = 0x3022
	shaderEGLAlphaSize      = 0x3021
	shaderEGLContextVersion = 0x3098
	shaderEGLOpenGLESAPI    = 0x30A0
	shaderEGLWidth          = 0x3057
	shaderEGLHeight         = 0x3056
	shaderEGLSurfaceless    = 0x31DD
	shaderEGLES3            = 0x0040
	shaderGLVertex          = 0x8B31
	shaderGLFragment        = 0x8B30
	shaderGLCompileStatus   = 0x8B81
	shaderGLLinkStatus      = 0x8B82
	shaderGLInfoLogLength   = 0x8B84
	shaderGLTriangles       = 0x0004
	shaderGLRGBA            = 0x1908
	shaderGLUnsignedByte    = 0x1401
	shaderGLPackAlignment   = 0x0D05
)

type shaderEGL struct {
	getProc     func(string) uintptr
	getDisplay  func(uintptr) uintptr
	initialize  func(uintptr, *int32, *int32) uint32
	bindAPI     func(uint32) uint32
	choose      func(uintptr, []int32, []uintptr, int32, *int32) uint32
	createCtx   func(uintptr, uintptr, uintptr, []int32) uintptr
	createPbuf  func(uintptr, uintptr, []int32) uintptr
	makeCurrent func(uintptr, uintptr, uintptr, uintptr) uint32
	destroyCtx  func(uintptr, uintptr) uint32
	destroySurf func(uintptr, uintptr) uint32
	terminate   func(uintptr) uint32
	release     func() uint32
}

type shaderGL struct {
	createShader    func(uint32) uint32
	shaderSource    func(uint32, int32, []uintptr, uintptr)
	compileShader   func(uint32)
	getShaderiv     func(uint32, uint32, *int32)
	getShaderLog    func(uint32, int32, *int32, []byte)
	deleteShader    func(uint32)
	createProgram   func() uint32
	attachShader    func(uint32, uint32)
	linkProgram     func(uint32)
	getProgramiv    func(uint32, uint32, *int32)
	getProgramLog   func(uint32, int32, *int32, []byte)
	deleteProgram   func(uint32)
	useProgram      func(uint32)
	getUniform      func(uint32, string) int32
	uniform2f       func(int32, float32, float32)
	uniform1f       func(int32, float32)
	viewport        func(int32, int32, int32, int32)
	drawArrays      func(uint32, int32, int32)
	readPixels      func(int32, int32, int32, int32, uint32, uint32, []byte)
	pixelStorei     func(uint32, int32)
	genVertexArrays func(int32, *uint32)
	bindVertexArray func(uint32)
	deleteVAO       func(int32, *uint32)
}

type shaderProgram struct {
	id       uint32
	err      error
	uniforms map[string]int32
}

type shaderRequest struct {
	dst      []byte
	width    int
	height   int
	source   string
	uniforms Uniforms
}

type shaderDriverLinux struct {
	requests chan shaderRequest
	results  chan error
	stopped  chan struct{}
	mu       sync.Mutex
	closed   bool
}

// shared: an EGL display must stay initialized until its last shader context closes.
var shaderDisplays = struct {
	sync.Mutex
	refs map[uintptr]int
}{refs: make(map[uintptr]int)}

func openShaderDriver() (shaderDriver, error) {
	d := &shaderDriverLinux{
		requests: make(chan shaderRequest),
		results:  make(chan error),
		stopped:  make(chan struct{}),
	}
	go d.run()

	if err := <-d.results; err != nil {
		return nil, err
	}

	return d, nil
}

func (d *shaderDriverLinux) draw(dst []byte, w, h int, source string, uniforms Uniforms) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return errors.New("shader driver is closed")
	}

	d.requests <- shaderRequest{dst: dst, width: w, height: h, source: source, uniforms: uniforms}

	return <-d.results
}

func (d *shaderDriverLinux) close() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return
	}

	d.closed = true
	close(d.requests)
	<-d.stopped
}

func (d *shaderDriverLinux) run() {
	defer close(d.stopped)

	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	ctx, err := newShaderGL()
	d.results <- err

	if err != nil {
		return
	}

	defer ctx.cleanup()

	for req := range d.requests {
		if req.width <= 0 || req.height <= 0 || len(req.dst) != req.width*req.height*4 {
			d.results <- fmt.Errorf("invalid shader output dimensions")

			continue
		}

		p := ctx.programs[req.source]
		if p == nil {
			p = makeShaderProgram(&ctx.gl, req.source)
			ctx.programs[req.source] = p
		}

		if p.err != nil {
			d.results <- p.err

			continue
		}

		if err := ctx.resize(req.width, req.height); err != nil {
			d.results <- err

			continue
		}

		ctx.draw(req, p)

		d.results <- nil
	}
}

func (c *shaderContext) draw(req shaderRequest, p *shaderProgram) {
	gl := &c.gl
	gl.viewport(0, 0, int32(req.width), int32(req.height))
	gl.useProgram(p.id)

	resolution := uniformLocation(gl, p, "uResolution")
	if resolution >= 0 {
		gl.uniform2f(resolution, float32(req.width), float32(req.height))
	}

	for name, value := range req.uniforms {
		loc := uniformLocation(gl, p, name)
		if loc >= 0 {
			gl.uniform1f(loc, float32(value))
		}
	}

	for name, loc := range p.uniforms {
		if name != "uResolution" {
			if _, ok := req.uniforms[name]; !ok && loc >= 0 {
				gl.uniform1f(loc, 0)
			}
		}
	}

	gl.drawArrays(shaderGLTriangles, 0, 3)

	if len(c.bottomUp) != len(req.dst) {
		c.bottomUp = make([]byte, len(req.dst))
	}

	gl.readPixels(0, 0, int32(req.width), int32(req.height), shaderGLRGBA, shaderGLUnsignedByte, c.bottomUp)

	rowBytes := req.width * 4
	for y := range req.height {
		copy(req.dst[y*rowBytes:(y+1)*rowBytes], c.bottomUp[(req.height-1-y)*rowBytes:(req.height-y)*rowBytes])
	}
}

func uniformLocation(gl *shaderGL, p *shaderProgram, name string) int32 {
	if loc, ok := p.uniforms[name]; ok {
		return loc
	}

	loc := gl.getUniform(p.id, name)

	p.uniforms[name] = loc

	return loc
}

func makeShaderProgram(gl *shaderGL, fragmentSource string) *shaderProgram {
	p := &shaderProgram{uniforms: make(map[string]int32)}
	vertex, log := compileShader(gl, shaderGLVertex, shaderVertex)

	if vertex == 0 {
		p.err = fmt.Errorf("compile vertex shader: %s", log)

		return p
	}

	fragment, log := compileShader(gl, shaderGLFragment, fragmentSource)
	if fragment == 0 {
		p.err = fmt.Errorf("compile fragment shader: %s", log)

		gl.deleteShader(vertex)

		return p
	}

	p.id = gl.createProgram()
	gl.attachShader(p.id, vertex)
	gl.attachShader(p.id, fragment)
	gl.linkProgram(p.id)
	gl.deleteShader(vertex)
	gl.deleteShader(fragment)

	var linked int32

	gl.getProgramiv(p.id, shaderGLLinkStatus, &linked)

	if linked == 0 {
		p.err = fmt.Errorf("link shader program: %s", shaderProgramLog(gl, p.id))
		gl.deleteProgram(p.id)

		p.id = 0
	}

	return p
}

func compileShader(gl *shaderGL, kind uint32, source string) (uint32, string) {
	shader := gl.createShader(kind)

	text := append([]byte(source), 0)
	gl.shaderSource(shader, 1, []uintptr{uintptr(unsafe.Pointer(&text[0]))}, 0)
	gl.compileShader(shader)

	var compiled int32

	gl.getShaderiv(shader, shaderGLCompileStatus, &compiled)
	runtime.KeepAlive(text)

	if compiled == 0 {
		log := shaderShaderLog(gl, shader)
		gl.deleteShader(shader)

		return 0, log
	}

	return shader, ""
}

func shaderShaderLog(gl *shaderGL, shader uint32) string {
	var length int32

	gl.getShaderiv(shader, shaderGLInfoLogLength, &length)

	if length < 1 {
		return "no compiler diagnostic"
	}

	log := make([]byte, length)
	gl.getShaderLog(shader, length, nil, log)

	return string(log)
}

func shaderProgramLog(gl *shaderGL, program uint32) string {
	var length int32

	gl.getProgramiv(program, shaderGLInfoLogLength, &length)

	if length < 1 {
		return "no linker diagnostic"
	}

	log := make([]byte, length)
	gl.getProgramLog(program, length, nil, log)

	return string(log)
}

type shaderContext struct {
	e                                 shaderEGL
	gl                                shaderGL
	eglLib, glLib                     uintptr
	display, config, surface, context uintptr
	acquired                          bool
	vao                               uint32
	programs                          map[string]*shaderProgram
	width, height                     int
	bottomUp                          []byte
}

func newShaderGL() (*shaderContext, error) {
	c := &shaderContext{}
	if err := c.init(); err != nil {
		c.cleanup()

		return nil, err
	}

	c.programs = make(map[string]*shaderProgram)
	c.width, c.height = 1, 1
	c.bottomUp = make([]byte, 4)

	return c, nil
}

func (c *shaderContext) resize(w, h int) error {
	if w == c.width && h == c.height {
		return nil
	}

	next := c.e.createPbuf(
		c.display,
		c.config,
		[]int32{shaderEGLWidth, int32(w), shaderEGLHeight, int32(h), shaderEGLEmpty},
	)
	if next == 0 || c.e.makeCurrent(c.display, next, next, c.context) == 0 {
		if next != 0 {
			_ = c.e.destroySurf(c.display, next)
		}

		return fmt.Errorf("%w: resize GLES3 pbuffer to %dx%d", ErrShaderUnavailable, w, h)
	}

	_ = c.e.destroySurf(c.display, c.surface)
	c.surface = next
	c.width, c.height = w, h

	return nil
}

func (c *shaderContext) init() error {
	var err error

	c.eglLib, err = purego.Dlopen("libEGL.so.1", purego.RTLD_NOW)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrShaderUnavailable, err)
	}

	if err = c.e.bind(c.eglLib); err != nil {
		return err
	}

	if ptr := c.e.getProc("eglGetPlatformDisplayEXT"); ptr != 0 {
		var getPlatform func(uint32, uintptr, uintptr) uintptr

		purego.RegisterFunc(&getPlatform, ptr)

		c.display = getPlatform(shaderEGLSurfaceless, 0, 0)
	}

	if c.display == 0 {
		c.display = c.e.getDisplay(0)
	}

	if c.display == 0 {
		return fmt.Errorf("%w: initialize surfaceless EGL", ErrShaderUnavailable)
	}

	if err = shaderAcquireDisplay(c.e, c.display); err != nil {
		return fmt.Errorf("%w: %v", ErrShaderUnavailable, err)
	}

	c.acquired = true
	if c.e.bindAPI(shaderEGLOpenGLESAPI) == 0 {
		return fmt.Errorf("%w: bind GLES API", ErrShaderUnavailable)
	}

	if err := c.createSurface(); err != nil {
		return err
	}

	c.glLib, err = purego.Dlopen("libGLESv2.so.2", purego.RTLD_NOW)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrShaderUnavailable, err)
	}

	if err = c.gl.bind(c.glLib, c.e); err != nil {
		return err
	}

	c.gl.genVertexArrays(1, &c.vao)
	c.gl.bindVertexArray(c.vao)
	c.gl.pixelStorei(shaderGLPackAlignment, 1)

	return nil
}

func (c *shaderContext) createSurface() error {
	configs := make([]uintptr, 1)

	var count int32

	attrs := []int32{
		shaderEGLSurfaceType, shaderEGLPbuffer, shaderEGLRenderableType, shaderEGLOpenGLES | shaderEGLES3,
		shaderEGLRedSize, 8, shaderEGLGreenSize, 8, shaderEGLBlueSize, 8, shaderEGLAlphaSize, 8, shaderEGLEmpty,
	}

	if c.e.choose(c.display, attrs, configs, 1, &count) == 0 || count == 0 {
		return fmt.Errorf("%w: choose GLES3 EGL config", ErrShaderUnavailable)
	}

	c.config = configs[0]
	c.context = c.e.createCtx(c.display, c.config, 0, []int32{shaderEGLContextVersion, 3, shaderEGLEmpty})
	c.surface = c.e.createPbuf(c.display, c.config, []int32{shaderEGLWidth, 1, shaderEGLHeight, 1, shaderEGLEmpty})

	if c.context == 0 || c.surface == 0 || c.e.makeCurrent(c.display, c.surface, c.surface, c.context) == 0 {
		return fmt.Errorf("%w: create GLES3 EGL context", ErrShaderUnavailable)
	}

	return nil
}

func (c *shaderContext) cleanup() {
	if c.programs != nil {
		for _, p := range c.programs {
			if p.id != 0 {
				c.gl.deleteProgram(p.id)
			}
		}

		c.gl.deleteVAO(1, &c.vao)
	}

	if c.display != 0 {
		if c.context != 0 {
			_ = c.e.makeCurrent(c.display, 0, 0, 0)
			_ = c.e.destroyCtx(c.display, c.context)
		}

		if c.surface != 0 {
			_ = c.e.destroySurf(c.display, c.surface)
		}

		if c.acquired {
			shaderReleaseDisplay(c.e, c.display)
		}

		_ = c.e.release()
	}

	if c.glLib != 0 {
		_ = purego.Dlclose(c.glLib)
	}

	if c.eglLib != 0 {
		_ = purego.Dlclose(c.eglLib)
	}
}

func (e *shaderEGL) bind(eglLib uintptr) error {
	bind := func(name string, dst any) error {
		ptr, bindErr := purego.Dlsym(eglLib, name)
		if bindErr != nil {
			return bindErr
		}

		purego.RegisterFunc(dst, ptr)

		return nil
	}
	for _, item := range []struct {
		name string
		dst  any
	}{
		{"eglGetProcAddress", &e.getProc},
		{"eglGetDisplay", &e.getDisplay},
		{"eglInitialize", &e.initialize},
		{"eglBindAPI", &e.bindAPI},
		{"eglChooseConfig", &e.choose},
		{"eglCreateContext", &e.createCtx},
		{"eglCreatePbufferSurface", &e.createPbuf},
		{"eglMakeCurrent", &e.makeCurrent},
		{"eglDestroyContext", &e.destroyCtx},
		{"eglDestroySurface", &e.destroySurf},
		{"eglTerminate", &e.terminate},
		{"eglReleaseThread", &e.release},
	} {
		if err := bind(item.name, item.dst); err != nil {
			return fmt.Errorf("%w: %v", ErrShaderUnavailable, err)
		}
	}

	return nil
}

func (gl *shaderGL) bind(glLib uintptr, e shaderEGL) error {
	glBind := func(name string, dst any) error {
		ptr, lookupErr := purego.Dlsym(glLib, name)
		if lookupErr != nil {
			ptr = e.getProc(name)
		}

		if ptr == 0 {
			return fmt.Errorf("missing %s", name)
		}

		purego.RegisterFunc(dst, ptr)

		return nil
	}
	for _, item := range []struct {
		name string
		dst  any
	}{
		{"glCreateShader", &gl.createShader},
		{"glShaderSource", &gl.shaderSource},
		{"glCompileShader", &gl.compileShader},
		{"glGetShaderiv", &gl.getShaderiv},
		{"glGetShaderInfoLog", &gl.getShaderLog},
		{"glDeleteShader", &gl.deleteShader},
		{"glCreateProgram", &gl.createProgram},
		{"glAttachShader", &gl.attachShader},
		{"glLinkProgram", &gl.linkProgram},
		{"glGetProgramiv", &gl.getProgramiv},
		{"glGetProgramInfoLog", &gl.getProgramLog},
		{"glDeleteProgram", &gl.deleteProgram},
		{"glUseProgram", &gl.useProgram},
		{"glGetUniformLocation", &gl.getUniform},
		{"glUniform2f", &gl.uniform2f},
		{"glUniform1f", &gl.uniform1f},
		{"glViewport", &gl.viewport},
		{"glDrawArrays", &gl.drawArrays},
		{"glReadPixels", &gl.readPixels},
		{"glPixelStorei", &gl.pixelStorei},
		{"glGenVertexArrays", &gl.genVertexArrays},
		{"glBindVertexArray", &gl.bindVertexArray},
		{"glDeleteVertexArrays", &gl.deleteVAO},
	} {
		if err := glBind(item.name, item.dst); err != nil {
			return fmt.Errorf("%w: %v", ErrShaderUnavailable, err)
		}
	}

	return nil
}

func shaderAcquireDisplay(e shaderEGL, display uintptr) error {
	shaderDisplays.Lock()
	defer shaderDisplays.Unlock()

	if shaderDisplays.refs[display] == 0 {
		var major, minor int32

		if e.initialize(display, &major, &minor) == 0 {
			return errors.New("eglInitialize failed")
		}
	}

	shaderDisplays.refs[display]++

	return nil
}

func shaderReleaseDisplay(e shaderEGL, display uintptr) {
	shaderDisplays.Lock()
	defer shaderDisplays.Unlock()

	if shaderDisplays.refs[display] <= 1 {
		delete(shaderDisplays.refs, display)

		_ = e.terminate(display)

		return
	}

	shaderDisplays.refs[display]--
}
