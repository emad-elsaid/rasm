// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"math"

	"github.com/ebitengine/purego"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/gl"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
)

type scene struct {
	program, buffer, depth                 uint32
	rotation, scale                        int32
	width, height                          int
	createShader                           func(uint32) uint32
	shaderSource                           func(uint32, int32, **byte, uintptr)
	compileShader, deleteShader            func(uint32)
	getShaderiv                            func(uint32, uint32, *int32)
	createProgram                          func() uint32
	attachShader                           func(uint32, uint32)
	bindAttribLocation                     func(uint32, uint32, string)
	linkProgram, useProgram, deleteProgram func(uint32)
	getProgramiv                           func(uint32, uint32, *int32)
	getUniformLocation                     func(uint32, string) int32
	uniform4f                              func(int32, float32, float32, float32, float32)
	uniform2f                              func(int32, float32, float32)
	genBuffers, deleteBuffers              func(int32, *uint32)
	genRenderbuffers, deleteRenderbuffers  func(int32, *uint32)
	bindBuffer, bindRenderbuffer           func(uint32, uint32)
	bufferData                             func(uint32, uintptr, []byte, uint32)
	renderbufferStorage                    func(uint32, uint32, int32, int32)
	framebufferRenderbuffer                func(uint32, uint32, uint32, uint32)
	checkFramebufferStatus                 func(uint32) uint32
	enable, enableVertexAttribArray, clear func(uint32)
	clearColor                             func(float32, float32, float32, float32)
	vertexAttribPointer                    func(uint32, int32, uint32, uint8, int32, uintptr)
	drawArrays                             func(uint32, int32, int32)
}

func newScene(ctx gpu.Context) (renderer, error) {
	switch c := ctx.(type) {
	case *gl.Context:
		if device, ok := c.Device().(*gl.Device); ok {
			return newGL(device)
		}
	case *vulkan.Context:
		if device, ok := c.Device().(*vulkan.Device); ok {
			return newVulkan(device)
		}
	}

	return nil, gpu.ErrNoDevice
}

func newGL(d *gl.Device) (*scene, error) {
	s := &scene{}
	for name, fn := range map[string]any{
		"glCreateShader": &s.createShader, "glShaderSource": &s.shaderSource,
		"glCompileShader": &s.compileShader, "glDeleteShader": &s.deleteShader,
		"glGetShaderiv": &s.getShaderiv, "glCreateProgram": &s.createProgram,
		"glAttachShader": &s.attachShader, "glBindAttribLocation": &s.bindAttribLocation,
		"glLinkProgram": &s.linkProgram, "glUseProgram": &s.useProgram,
		"glDeleteProgram": &s.deleteProgram, "glGetProgramiv": &s.getProgramiv,
		"glGetUniformLocation": &s.getUniformLocation, "glUniform4f": &s.uniform4f,
		"glUniform2f":  &s.uniform2f,
		"glGenBuffers": &s.genBuffers, "glDeleteBuffers": &s.deleteBuffers,
		"glGenRenderbuffers": &s.genRenderbuffers, "glDeleteRenderbuffers": &s.deleteRenderbuffers,
		"glBindBuffer": &s.bindBuffer, "glBindRenderbuffer": &s.bindRenderbuffer,
		"glBufferData": &s.bufferData, "glRenderbufferStorage": &s.renderbufferStorage,
		"glFramebufferRenderbuffer": &s.framebufferRenderbuffer, "glCheckFramebufferStatus": &s.checkFramebufferStatus,
		"glEnable": &s.enable, "glEnableVertexAttribArray": &s.enableVertexAttribArray,
		"glClear": &s.clear, "glClearColor": &s.clearColor,
		"glVertexAttribPointer": &s.vertexAttribPointer, "glDrawArrays": &s.drawArrays,
	} {
		addr := d.ProcAddr(name)
		if addr == 0 {
			return nil, fmt.Errorf("missing %s", name)
		}

		purego.RegisterFunc(fn, addr)
	}

	if err := s.link(); err != nil {
		s.close()

		return nil, err
	}

	s.genBuffers(1, &s.buffer)
	s.bindBuffer(arrayBuffer, s.buffer)
	s.bufferData(arrayBuffer, uintptr(len(mesh)), []byte(mesh), 0x88e4)
	s.genRenderbuffers(1, &s.depth)

	return s, nil
}

func (s *scene) link() error {
	s.program = s.createProgram()

	var ok int32

	for kind, source := range map[uint32]string{0x8b31: vertex, 0x8b30: fragment} {
		shader := s.createShader(kind)

		code := append([]byte(source), 0)
		ptr := &code[0]
		s.shaderSource(shader, 1, &ptr, 0)
		s.compileShader(shader)
		s.getShaderiv(shader, 0x8b81, &ok)

		if ok == 0 {
			s.deleteShader(shader)

			return fmt.Errorf("viewport: shader %#x failed to compile", kind)
		}

		s.attachShader(s.program, shader)
		s.deleteShader(shader)
	}

	s.bindAttribLocation(s.program, 0, "position")
	s.bindAttribLocation(s.program, 1, "normal")
	s.linkProgram(s.program)
	s.getProgramiv(s.program, 0x8b82, &ok)

	if ok == 0 {
		return errors.New("viewport: shader link failed")
	}

	s.rotation = s.getUniformLocation(s.program, "rotation")
	s.scale = s.getUniformLocation(s.program, "scale")

	return nil
}

func (s *scene) close() {
	s.deleteRenderbuffers(1, &s.depth)
	s.deleteBuffers(1, &s.buffer)
	s.deleteProgram(s.program)
}

func (s *scene) draw(ctx gpu.Context, cam camera) error {
	w, h := ctx.Target().Size()
	if w <= 0 || w > math.MaxInt32 || h <= 0 || h > math.MaxInt32 {
		return errors.New("viewport: invalid GL target size")
	}

	count := len(mesh) / stride
	if count > math.MaxInt32 {
		return errors.New("viewport: too many GL vertices")
	}

	if s.width != w || s.height != h {
		s.bindRenderbuffer(renderbuffer, s.depth)
		s.renderbufferStorage(renderbuffer, 0x81a5, int32(w), int32(h))
		s.framebufferRenderbuffer(framebuffer, 0x8d00, renderbuffer, s.depth)

		if s.checkFramebufferStatus(framebuffer) != 0x8cd5 {
			return errors.New("viewport: incomplete depth attachment")
		}

		s.width, s.height = w, h
	}

	s.enable(0x0b71)
	s.clearColor(.095, .115, .15, 1)
	s.clear(0x4100)
	s.useProgram(s.program)

	rot, scale := cam.rotation, cam.scale
	s.uniform4f(s.rotation, rot[0], rot[1], rot[2], rot[3])
	s.uniform2f(s.scale, scale[0], scale[1])

	s.bindBuffer(arrayBuffer, s.buffer)

	for i := range uint32(2) {
		s.enableVertexAttribArray(i)
		s.vertexAttribPointer(i, 3, 0x1402, 1, stride, uintptr(i)*6)
	}

	s.drawArrays(4, 0, int32(count))

	return nil
}
