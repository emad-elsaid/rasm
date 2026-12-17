// SPDX-License-Identifier: GPL-3.0-or-later

//go:build linux && !js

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

	e, eglLib, glLib, display, config, surface, context, gl, vao, err := newShaderGL()
	d.results <- err
	if err != nil {
		return
	}
	programs := make(map[string]*shaderProgram)
	width, height := 1, 1
	bottomUp := make([]byte, 4)
	defer func() {
		for _, p := range programs {
			if p.id != 0 {
				gl.deleteProgram(p.id)
			}
		}
		gl.deleteVAO(1, &vao)
		_ = e.makeCurrent(display, 0, 0, 0)
		_ = e.destroyCtx(display, context)
		_ = e.destroySurf(display, surface)
		shaderReleaseDisplay(e, display)
		_ = e.release()
		_ = purego.Dlclose(glLib)
		_ = purego.Dlclose(eglLib)
	}()

	for req := range d.requests {
		if req.width <= 0 || req.height <= 0 || len(req.dst) != req.width*req.height*4 {
			d.results <- fmt.Errorf("invalid shader output dimensions")
			continue
		}
		p := programs[req.source]
		if p == nil {
			p = makeShaderProgram(&gl, req.source)
			programs[req.source] = p
		}
		if p.err != nil {
			d.results <- p.err
			continue
		}
		if req.width != width || req.height != height {
			next := e.createPbuf(display, config, []int32{shaderEGLWidth, int32(req.width), shaderEGLHeight, int32(req.height), shaderEGLEmpty})
			if next == 0 || e.makeCurrent(display, next, next, context) == 0 {
				if next != 0 {
					_ = e.destroySurf(display, next)
				}
				d.results <- fmt.Errorf("%w: resize GLES3 pbuffer to %dx%d", ErrShaderUnavailable, req.width, req.height)
				continue
			}
			_ = e.destroySurf(display, surface)
			surface = next
			width, height = req.width, req.height
		}
		gl.viewport(0, 0, int32(req.width), int32(req.height))
		gl.useProgram(p.id)
		resolution := uniformLocation(&gl, p, "uResolution")
		if resolution >= 0 {
			gl.uniform2f(resolution, float32(req.width), float32(req.height))
		}

		for name, value := range req.uniforms {
			loc := uniformLocation(&gl, p, name)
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
		if len(bottomUp) != len(req.dst) {
			bottomUp = make([]byte, len(req.dst))
		}
		gl.readPixels(0, 0, int32(req.width), int32(req.height), shaderGLRGBA, shaderGLUnsignedByte, bottomUp)

		rowBytes := req.width * 4
		for y := 0; y < req.height; y++ {
			copy(req.dst[y*rowBytes:(y+1)*rowBytes], bottomUp[(req.height-1-y)*rowBytes:(req.height-y)*rowBytes])
		}
		d.results <- nil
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

func newShaderGL() (e shaderEGL, eglLib, glLib, display, config, surface, context uintptr, gl shaderGL, vao uint32, err error) {
	acquired := false
	eglLib, err = purego.Dlopen("libEGL.so.1", purego.RTLD_NOW)
	if err != nil {
		return e, 0, 0, 0, 0, 0, 0, gl, 0, fmt.Errorf("%w: %v", ErrShaderUnavailable, err)
	}
	defer func() {
		if err != nil {
			if display != 0 {
				if context != 0 {
					_ = e.makeCurrent(display, 0, 0, 0)
					_ = e.destroyCtx(display, context)
				}
				if surface != 0 {
					_ = e.destroySurf(display, surface)
				}
				if acquired {
					shaderReleaseDisplay(e, display)
				}
				_ = e.release()
			}
			if glLib != 0 {
				_ = purego.Dlclose(glLib)
			}
			_ = purego.Dlclose(eglLib)
		}
	}()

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
		{"eglGetProcAddress", &e.getProc}, {"eglGetDisplay", &e.getDisplay},
		{"eglInitialize", &e.initialize}, {"eglBindAPI", &e.bindAPI},
		{"eglChooseConfig", &e.choose}, {"eglCreateContext", &e.createCtx},
		{"eglCreatePbufferSurface", &e.createPbuf}, {"eglMakeCurrent", &e.makeCurrent},
		{"eglDestroyContext", &e.destroyCtx}, {"eglDestroySurface", &e.destroySurf},
		{"eglTerminate", &e.terminate}, {"eglReleaseThread", &e.release},
	} {
		if err = bind(item.name, item.dst); err != nil {
			err = fmt.Errorf("%w: %v", ErrShaderUnavailable, err)
			return
		}
	}
	if ptr := e.getProc("eglGetPlatformDisplayEXT"); ptr != 0 {
		var getPlatform func(uint32, uintptr, uintptr) uintptr
		purego.RegisterFunc(&getPlatform, ptr)
		display = getPlatform(shaderEGLSurfaceless, 0, 0)
	}
	if display == 0 {
		display = e.getDisplay(0)
	}
	if display == 0 {
		err = fmt.Errorf("%w: initialize surfaceless EGL", ErrShaderUnavailable)
		return
	}
	if err = shaderAcquireDisplay(e, display); err != nil {
		err = fmt.Errorf("%w: %v", ErrShaderUnavailable, err)
		return
	}
	acquired = true
	if e.bindAPI(shaderEGLOpenGLESAPI) == 0 {
		err = fmt.Errorf("%w: bind GLES API", ErrShaderUnavailable)
		return
	}
	configs := make([]uintptr, 1)
	var count int32
	attrs := []int32{shaderEGLSurfaceType, shaderEGLPbuffer, shaderEGLRenderableType, shaderEGLOpenGLES | shaderEGLES3,
		shaderEGLRedSize, 8, shaderEGLGreenSize, 8, shaderEGLBlueSize, 8, shaderEGLAlphaSize, 8, shaderEGLEmpty}
	if e.choose(display, attrs, configs, 1, &count) == 0 || count == 0 {
		err = fmt.Errorf("%w: choose GLES3 EGL config", ErrShaderUnavailable)
		return
	}
	config = configs[0]
	context = e.createCtx(display, config, 0, []int32{shaderEGLContextVersion, 3, shaderEGLEmpty})
	surface = e.createPbuf(display, config, []int32{shaderEGLWidth, 1, shaderEGLHeight, 1, shaderEGLEmpty})
	if context == 0 || surface == 0 || e.makeCurrent(display, surface, surface, context) == 0 {
		err = fmt.Errorf("%w: create GLES3 EGL context", ErrShaderUnavailable)
		return
	}
	glLib, err = purego.Dlopen("libGLESv2.so.2", purego.RTLD_NOW)
	if err != nil {
		err = fmt.Errorf("%w: %v", ErrShaderUnavailable, err)
		return
	}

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
		{"glCreateShader", &gl.createShader}, {"glShaderSource", &gl.shaderSource},
		{"glCompileShader", &gl.compileShader}, {"glGetShaderiv", &gl.getShaderiv},
		{"glGetShaderInfoLog", &gl.getShaderLog}, {"glDeleteShader", &gl.deleteShader},
		{"glCreateProgram", &gl.createProgram}, {"glAttachShader", &gl.attachShader},
		{"glLinkProgram", &gl.linkProgram}, {"glGetProgramiv", &gl.getProgramiv},
		{"glGetProgramInfoLog", &gl.getProgramLog}, {"glDeleteProgram", &gl.deleteProgram},
		{"glUseProgram", &gl.useProgram}, {"glGetUniformLocation", &gl.getUniform},
		{"glUniform2f", &gl.uniform2f}, {"glUniform1f", &gl.uniform1f},
		{"glViewport", &gl.viewport}, {"glDrawArrays", &gl.drawArrays},
		{"glReadPixels", &gl.readPixels}, {"glPixelStorei", &gl.pixelStorei},
		{"glGenVertexArrays", &gl.genVertexArrays}, {"glBindVertexArray", &gl.bindVertexArray},
		{"glDeleteVertexArrays", &gl.deleteVAO},
	} {
		if err = glBind(item.name, item.dst); err != nil {
			err = fmt.Errorf("%w: %v", ErrShaderUnavailable, err)
			return
		}
	}
	gl.genVertexArrays(1, &vao)
	gl.bindVertexArray(vao)
	gl.pixelStorei(shaderGLPackAlignment, 1)
	return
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
