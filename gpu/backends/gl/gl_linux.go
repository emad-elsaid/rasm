//go:build linux && !js

// GLES2 entry points, loaded with purego from libGLESv2 or eglGetProcAddress.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gl

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
)

// GL constants, from GLES2/gl2.h and gl2ext.h.
const (
	glDepthTest          = 0x0B71
	glCullFace           = 0x0B44
	glBlend              = 0x0BE2
	glOne                = 0x0001
	glOneMinusSrcAlpha   = 0x0303
	glBlendFuncAdd       = 0x8006
	glScissorTest        = 0x0C11
	glColorBufferBit     = 0x4000
	glTexture2D          = 0x0DE1
	glTexture0           = 0x84C0
	glRGBA               = 0x1908
	glUnsignedByte       = 0x1401
	glTextureMinFilter   = 0x2801
	glTextureMagFilter   = 0x2800
	glTextureWrapS       = 0x2802
	glTextureWrapT       = 0x2803
	glLinear             = 0x2601
	glNearest            = 0x2600
	glClampToEdge        = 0x812F
	glMaxTextureSize     = 0x0D33
	glVertexShader       = 0x8B31
	glFragmentShader     = 0x8B30
	glCompileStatus      = 0x8B81
	glLinkStatus         = 0x8B82
	glArrayBuffer        = 0x8892
	glDynamicDraw        = 0x88E8
	glTriangles          = 0x0004
	glFloat              = 0x1406
	glFramebuffer        = 0x8D40
	glColorAttachment0   = 0x8CE0
	glFramebufferDone    = 0x8CD5
	glUnpackAlignment    = 0x0CF5
	glPackAlignment      = 0x0D05
	glNoError            = 0
	glVersionString      = 0x1F02
	glRendererString     = 0x1F01
	glShaderInfoLogLimit = 4096
)

// The shader pair is GLSL 100, byte for byte the pair the WebGL presenter
// compiles, so both backends rasterize the same vertices the same way.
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

// glAPI is the dynamically bound GLES2 surface.
type glAPI struct {
	lib uintptr

	getString     func(uint32) unsafe.Pointer
	getError      func() uint32
	getIntegerv   func(uint32, *int32)
	viewport      func(int32, int32, int32, int32)
	scissor       func(int32, int32, int32, int32)
	enable        func(uint32)
	disable       func(uint32)
	clearColor    func(float32, float32, float32, float32)
	clear         func(uint32)
	blendFunc     func(uint32, uint32)
	blendEquation func(uint32)
	pixelStorei   func(uint32, int32)

	createShader       func(uint32) uint32
	shaderSource       func(uint32, int32, []uintptr, uintptr)
	compileShader      func(uint32)
	getShaderiv        func(uint32, uint32, *int32)
	getShaderInfoLog   func(uint32, int32, *int32, []byte)
	deleteShader       func(uint32)
	createProgram      func() uint32
	attachShader       func(uint32, uint32)
	linkProgram        func(uint32)
	getProgramiv       func(uint32, uint32, *int32)
	getProgramInfoLog  func(uint32, int32, *int32, []byte)
	deleteProgram      func(uint32)
	useProgram         func(uint32)
	getAttribLocation  func(uint32, string) int32
	getUniformLocation func(uint32, string) int32
	uniform1i          func(int32, int32)
	uniform2f          func(int32, float32, float32)

	genBuffers              func(int32, *uint32)
	bindBuffer              func(uint32, uint32)
	bufferData              func(uint32, uintptr, []byte, uint32)
	deleteBuffers           func(int32, *uint32)
	enableVertexAttribArray func(uint32)
	vertexAttribPointer     func(uint32, int32, uint32, uint8, int32, uintptr)
	drawArrays              func(uint32, int32, int32)

	genTextures    func(int32, *uint32)
	bindTexture    func(uint32, uint32)
	texParameteri  func(uint32, uint32, int32)
	texImage2D     func(uint32, int32, int32, int32, int32, int32, uint32, uint32, []byte)
	texSubImage2D  func(uint32, int32, int32, int32, int32, int32, uint32, uint32, []byte)
	activeTexture  func(uint32)
	deleteTextures func(int32, *uint32)

	genFramebuffers        func(int32, *uint32)
	bindFramebuffer        func(uint32, uint32)
	framebufferTexture2D   func(uint32, uint32, uint32, uint32, int32)
	checkFramebufferStatus func(uint32) uint32
	deleteFramebuffers     func(int32, *uint32)
	readPixels             func(int32, int32, int32, int32, uint32, uint32, []byte)
	flush                  func()
}

// loadGL binds libGLESv2.so.2, falling back to eglGetProcAddress.
func loadGL(proc func(string) uintptr) (*glAPI, error) {
	lib, err := purego.Dlopen("libGLESv2.so.2", purego.RTLD_NOW)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoGL, err)
	}
	sym := func(name string) uintptr {
		if p, err := purego.Dlsym(lib, name); err == nil && p != 0 {
			return p
		}
		if proc != nil {
			if p := proc(name); p != 0 {
				return p
			}
		}
		return 0
	}
	g := &glAPI{lib: lib}
	var missing []string
	bind := func(name string, dst any) {
		p := sym(name)
		if p == 0 {
			missing = append(missing, name)
			return
		}
		purego.RegisterFunc(dst, p)
	}
	bind("glGetString", &g.getString)
	bind("glGetError", &g.getError)
	bind("glGetIntegerv", &g.getIntegerv)
	bind("glViewport", &g.viewport)
	bind("glScissor", &g.scissor)
	bind("glEnable", &g.enable)
	bind("glDisable", &g.disable)
	bind("glClearColor", &g.clearColor)
	bind("glClear", &g.clear)
	bind("glBlendFunc", &g.blendFunc)
	bind("glBlendEquation", &g.blendEquation)
	bind("glPixelStorei", &g.pixelStorei)
	bind("glCreateShader", &g.createShader)
	bind("glShaderSource", &g.shaderSource)
	bind("glCompileShader", &g.compileShader)
	bind("glGetShaderiv", &g.getShaderiv)
	bind("glGetShaderInfoLog", &g.getShaderInfoLog)
	bind("glDeleteShader", &g.deleteShader)
	bind("glCreateProgram", &g.createProgram)
	bind("glAttachShader", &g.attachShader)
	bind("glLinkProgram", &g.linkProgram)
	bind("glGetProgramiv", &g.getProgramiv)
	bind("glGetProgramInfoLog", &g.getProgramInfoLog)
	bind("glDeleteProgram", &g.deleteProgram)
	bind("glUseProgram", &g.useProgram)
	bind("glGetAttribLocation", &g.getAttribLocation)
	bind("glGetUniformLocation", &g.getUniformLocation)
	bind("glUniform1i", &g.uniform1i)
	bind("glUniform2f", &g.uniform2f)
	bind("glGenBuffers", &g.genBuffers)
	bind("glBindBuffer", &g.bindBuffer)
	bind("glBufferData", &g.bufferData)
	bind("glDeleteBuffers", &g.deleteBuffers)
	bind("glEnableVertexAttribArray", &g.enableVertexAttribArray)
	bind("glVertexAttribPointer", &g.vertexAttribPointer)
	bind("glDrawArrays", &g.drawArrays)
	bind("glGenTextures", &g.genTextures)
	bind("glBindTexture", &g.bindTexture)
	bind("glTexParameteri", &g.texParameteri)
	bind("glTexImage2D", &g.texImage2D)
	bind("glTexSubImage2D", &g.texSubImage2D)
	bind("glActiveTexture", &g.activeTexture)
	bind("glDeleteTextures", &g.deleteTextures)
	bind("glGenFramebuffers", &g.genFramebuffers)
	bind("glBindFramebuffer", &g.bindFramebuffer)
	bind("glFramebufferTexture2D", &g.framebufferTexture2D)
	bind("glCheckFramebufferStatus", &g.checkFramebufferStatus)
	bind("glDeleteFramebuffers", &g.deleteFramebuffers)
	bind("glReadPixels", &g.readPixels)
	bind("glFlush", &g.flush)
	if len(missing) > 0 {
		purego.Dlclose(lib)
		return nil, fmt.Errorf("%w: missing %v", ErrNoGL, missing)
	}
	g.pixelStorei(glUnpackAlignment, 1)
	g.pixelStorei(glPackAlignment, 1)
	return g, nil
}

func (g *glAPI) close() {
	if g.lib != 0 {
		purego.Dlclose(g.lib)
		g.lib = 0
	}
}

// compileStage compiles one stage and reports the driver log on failure.
func (g *glAPI) compileStage(kind uint32, src string) (uint32, error) {
	sh := g.createShader(kind)
	csrc := append([]byte(src), 0)
	ptrs := []uintptr{uintptr(unsafe.Pointer(&csrc[0]))}
	g.shaderSource(sh, 1, ptrs, 0)
	runtime.KeepAlive(csrc)
	g.compileShader(sh)
	var ok int32
	g.getShaderiv(sh, glCompileStatus, &ok)
	if ok == 0 {
		log := g.infoLog(func(buf []byte, n *int32) {
			g.getShaderInfoLog(sh, int32(len(buf)), n, buf)
		})
		g.deleteShader(sh)
		return 0, fmt.Errorf("gl: compile shader: %s", log)
	}
	return sh, nil
}

// buildProgram links the GLSL 100 pair.
func (g *glAPI) buildProgram() (uint32, error) {
	vs, err := g.compileStage(glVertexShader, vertexShaderSrc)
	if err != nil {
		return 0, err
	}
	fs, err := g.compileStage(glFragmentShader, fragmentShaderSrc)
	if err != nil {
		g.deleteShader(vs)
		return 0, err
	}
	prog := g.createProgram()
	g.attachShader(prog, vs)
	g.attachShader(prog, fs)
	g.linkProgram(prog)
	g.deleteShader(vs)
	g.deleteShader(fs)
	var ok int32
	g.getProgramiv(prog, glLinkStatus, &ok)
	if ok == 0 {
		log := g.infoLog(func(buf []byte, n *int32) {
			g.getProgramInfoLog(prog, int32(len(buf)), n, buf)
		})
		g.deleteProgram(prog)
		return 0, fmt.Errorf("gl: link program: %s", log)
	}
	return prog, nil
}

// infoLog reads a shader or program log into a NUL-trimmed string.
func (g *glAPI) infoLog(read func(buf []byte, n *int32)) string {
	buf := make([]byte, glShaderInfoLogLimit)
	var n int32
	read(buf, &n)
	if n <= 0 {
		return ""
	}
	if int(n) > len(buf) {
		n = int32(len(buf))
	}
	return string(buf[:n])
}

// glString reads a zero-terminated GL string.
func (g *glAPI) glString(name uint32) string {
	return cString(g.getString(name))
}
