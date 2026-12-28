//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

// GLES entry points, loaded with purego from libGLESv2 or eglGetProcAddress.

package gl

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/ebitengine/purego"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

// OpenGL ES 2.0 and extension constants.
const (
	glDepthTest          = 0x0B71
	glCullFace           = 0x0B44
	glBlend              = 0x0BE2
	glOne                = 0x0001
	glOneMinusSrcAlpha   = 0x0303
	glConstantColor      = 0x8001
	glOneMinusSrcColor   = 0x0301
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
	glTriangleStrip      = 0x0005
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

// glAPI is the dynamically bound GLES surface.
type glAPI struct {
	lib  uintptr
	args [6]uintptr

	getString         func(uint32) *byte
	getError          func() uint32
	getIntegerv       func(uint32, *int32)
	viewport          func(int32, int32, int32, int32)
	scissor           func(int32, int32, int32, int32)
	enable            func(uint32)
	disable           func(uint32)
	clearColor        func(float32, float32, float32, float32)
	clear             func(uint32)
	blendFunc         func(uint32, uint32)
	blendColor        func(float32, float32, float32, float32)
	blendFuncSeparate func(uint32, uint32, uint32, uint32)
	blendEquation     func(uint32)
	pixelStorei       func(uint32, int32)

	createShader       func(uint32) uint32
	shaderSource       func(uint32, int32, []*byte, uintptr)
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
	useProgramAddr     uintptr
	getAttribLocation  func(uint32, string) int32
	getUniformLocation func(uint32, string) int32
	uniform1i          func(int32, int32)
	uniform2f          func(int32, float32, float32)
	uniform4fv         func(int32, int32, *float32)

	genBuffers              func(int32, *uint32)
	bindBuffer              func(uint32, uint32)
	bufferData              func(uint32, uintptr, []byte, uint32)
	deleteBuffers           func(int32, *uint32)
	enableVertexAttribArray func(uint32)
	vertexAttribPointerAddr uintptr
	drawArrays              func(uint32, int32, int32)
	drawArraysInstanced     uintptr
	vertexAttribDivisor     func(uint32, uint32)
	genVertexArrays         func(int32, *uint32)
	bindVertexArrayAddr     uintptr
	deleteVertexArrays      func(int32, *uint32)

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
	finish                 func()
}

// loadGL binds libGLESv2.so.2, falling back to eglGetProcAddress.
func loadGL(proc func(string) uintptr) (*glAPI, error) {
	lib, err := purego.Dlopen("libGLESv2.so.2", purego.RTLD_NOW)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoGL, err)
	}

	g := &glAPI{lib: lib}

	var missing []string

	bind := func(name string, dst any) {
		p, _ := purego.Dlsym(lib, name)
		if p == 0 && proc != nil {
			p = proc(name)
		}

		if p == 0 {
			missing = append(missing, name)

			return
		}

		if addr, ok := dst.(*uintptr); ok {
			*addr = p

			return
		}

		purego.RegisterFunc(dst, p)
	}

	g.bindStateAndShaders(bind)
	g.bindDrawing(bind)

	if len(missing) > 0 {
		_ = purego.Dlclose(lib)

		return nil, fmt.Errorf("%w: missing %v", ErrNoGL, missing)
	}

	if strings.HasPrefix(g.glString(glVersionString), "OpenGL ES 3.") {
		bind("glDrawArraysInstanced", &g.drawArraysInstanced)
		bind("glVertexAttribDivisor", &g.vertexAttribDivisor)
		bind("glGenVertexArrays", &g.genVertexArrays)
		bind("glBindVertexArray", &g.bindVertexArrayAddr)
		bind("glDeleteVertexArrays", &g.deleteVertexArrays)

		if len(missing) != 0 {
			g.drawArraysInstanced = 0
		}
	}

	g.pixelStorei(glUnpackAlignment, 1)
	g.pixelStorei(glPackAlignment, 1)

	return g, nil
}

func (g *glAPI) bindStateAndShaders(bind func(string, any)) {
	for _, item := range []struct {
		name string
		dst  any
	}{
		{"glGetString", &g.getString},
		{"glGetError", &g.getError},
		{"glGetIntegerv", &g.getIntegerv},

		{"glViewport", &g.viewport},
		{"glScissor", &g.scissor},
		{"glEnable", &g.enable},
		{"glDisable", &g.disable},
		{"glClearColor", &g.clearColor},
		{"glClear", &g.clear},
		{"glBlendFunc", &g.blendFunc},
		{"glBlendColor", &g.blendColor},
		{"glBlendFuncSeparate", &g.blendFuncSeparate},
		{"glBlendEquation", &g.blendEquation},
		{"glPixelStorei", &g.pixelStorei},

		{"glCreateShader", &g.createShader},
		{"glShaderSource", &g.shaderSource},
		{"glCompileShader", &g.compileShader},
		{"glGetShaderiv", &g.getShaderiv},
		{"glGetShaderInfoLog", &g.getShaderInfoLog},
		{"glDeleteShader", &g.deleteShader},

		{"glCreateProgram", &g.createProgram},
		{"glAttachShader", &g.attachShader},
		{"glLinkProgram", &g.linkProgram},
		{"glGetProgramiv", &g.getProgramiv},
		{"glGetProgramInfoLog", &g.getProgramInfoLog},
		{"glDeleteProgram", &g.deleteProgram},
		{"glUseProgram", &g.useProgramAddr},

		{"glGetAttribLocation", &g.getAttribLocation},
		{"glGetUniformLocation", &g.getUniformLocation},
		{"glUniform1i", &g.uniform1i},
		{"glUniform2f", &g.uniform2f},
		{"glUniform4fv", &g.uniform4fv},
	} {
		bind(item.name, item.dst)
	}
}

func (g *glAPI) bindDrawing(bind func(string, any)) {
	for _, item := range []struct {
		name string
		dst  any
	}{
		{"glGenBuffers", &g.genBuffers},
		{"glBindBuffer", &g.bindBuffer},
		{"glBufferData", &g.bufferData},
		{"glDeleteBuffers", &g.deleteBuffers},
		{"glEnableVertexAttribArray", &g.enableVertexAttribArray},
		{"glVertexAttribPointer", &g.vertexAttribPointerAddr},
		{"glDrawArrays", &g.drawArrays},

		{"glGenTextures", &g.genTextures},
		{"glBindTexture", &g.bindTexture},
		{"glTexParameteri", &g.texParameteri},
		{"glTexImage2D", &g.texImage2D},
		{"glTexSubImage2D", &g.texSubImage2D},
		{"glActiveTexture", &g.activeTexture},
		{"glDeleteTextures", &g.deleteTextures},

		{"glGenFramebuffers", &g.genFramebuffers},
		{"glBindFramebuffer", &g.bindFramebuffer},
		{"glFramebufferTexture2D", &g.framebufferTexture2D},
		{"glCheckFramebufferStatus", &g.checkFramebufferStatus},
		{"glDeleteFramebuffers", &g.deleteFramebuffers},
		{"glReadPixels", &g.readPixels},
		{"glFlush", &g.flush},
		{"glFinish", &g.finish},
	} {
		bind(item.name, item.dst)
	}
}

// Direct integer calls avoid reflection allocations for every mixed-geometry batch.
func (g *glAPI) useProgram(prog uint32) {
	g.args[0] = uintptr(prog)
	_, _, _ = purego.SyscallN(g.useProgramAddr, g.args[:1]...)
}

func (g *glAPI) bindVertexArray(vao uint32) {
	g.args[0] = uintptr(vao)
	_, _, _ = purego.SyscallN(g.bindVertexArrayAddr, g.args[:1]...)
}

func (g *glAPI) floatAttribute(index uint32, size, stride, offset uintptr) {
	g.args = [6]uintptr{uintptr(index), size, glFloat, 0, stride, offset}
	_, _, _ = purego.SyscallN(g.vertexAttribPointerAddr, g.args[:]...)
}

func (g *glAPI) drawBoxes(prog, vao uint32, d frame.Draw, restore uint32) {
	g.useProgram(prog)
	g.bindVertexArray(vao)

	base := uintptr(d.First * frame.RoundedBytes)
	for i := range uint32(frame.RoundedVectors) {
		g.floatAttribute(i, 4, frame.RoundedBytes, base+uintptr(i)*16)
	}

	g.args = [6]uintptr{glTriangleStrip, 0, 4, uintptr(frame.Uint32(d.Count))}
	_, _, _ = purego.SyscallN(g.drawArraysInstanced, g.args[:4]...)
	g.bindVertexArray(0)
	g.useProgram(restore)
}

func (g *glAPI) close() {
	if g.lib != 0 {
		_ = purego.Dlclose(g.lib)
		g.lib = 0
	}
}

// compileStage compiles one stage and reports the driver log on failure.
func (g *glAPI) compileStage(kind uint32, src string) (uint32, error) {
	sh := g.createShader(kind)

	csrc := append([]byte(src), 0)
	g.shaderSource(sh, 1, []*byte{&csrc[0]}, 0)
	runtime.KeepAlive(csrc)
	g.compileShader(sh)

	var ok int32

	g.getShaderiv(sh, glCompileStatus, &ok)

	if ok == 0 {
		log := g.infoLog(func(buf []byte, n *int32) {
			g.getShaderInfoLog(sh, glShaderInfoLogLimit, n, buf)
		})
		g.deleteShader(sh)

		return 0, fmt.Errorf("gl: compile shader: %s", log)
	}

	return sh, nil
}

func (g *glAPI) buildProgram(vertex, fragment string) (uint32, error) {
	vs, err := g.compileStage(glVertexShader, vertex)
	if err != nil {
		return 0, err
	}

	fs, err := g.compileStage(glFragmentShader, fragment)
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
			g.getProgramInfoLog(prog, glShaderInfoLogLimit, n, buf)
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
		n = glShaderInfoLogLimit
	}

	return string(buf[:n])
}

// glString reads a zero-terminated GL string.
func (g *glAPI) glString(name uint32) string {
	return frame.CString(g.getString(name))
}
