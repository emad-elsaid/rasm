//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"syscall/js"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/webgl"
)

type scene struct {
	gl, program, buffer, depth js.Value
	rotation, scale            js.Value
	width, height              int
}

func newScene(ctx gpu.Context) (renderer, error) {
	c, ok := ctx.(*webgl.Context)
	if !ok {
		return nil, errors.New("viewport: expected a WebGL context")
	}

	gl := c.GL()
	s := &scene{gl: gl, program: gl.Call("createProgram")}

	if err := s.link(); err != nil {
		gl.Call("deleteProgram", s.program)

		return nil, err
	}

	s.buffer = gl.Call("createBuffer")
	s.depth = gl.Call("createRenderbuffer")

	data := js.Global().Get("Uint8Array").New(len(mesh))
	js.CopyBytesToJS(data, []byte(mesh))
	gl.Call("bindBuffer", arrayBuffer, s.buffer)
	gl.Call("bufferData", arrayBuffer, data, gl.Get("STATIC_DRAW"))

	return s, nil
}

func (s *scene) link() error {
	gl := s.gl
	for kind, source := range map[string]string{"VERTEX_SHADER": vertex, "FRAGMENT_SHADER": fragment} {
		shader := gl.Call("createShader", gl.Get(kind))
		gl.Call("shaderSource", shader, source)
		gl.Call("compileShader", shader)

		if !gl.Call("getShaderParameter", shader, gl.Get("COMPILE_STATUS")).Bool() {
			msg := gl.Call("getShaderInfoLog", shader).String()
			gl.Call("deleteShader", shader)

			return fmt.Errorf("viewport: %s: %s", kind, msg)
		}

		gl.Call("attachShader", s.program, shader)
		gl.Call("deleteShader", shader)
	}

	gl.Call("bindAttribLocation", s.program, 0, "position")
	gl.Call("bindAttribLocation", s.program, 1, "normal")
	gl.Call("linkProgram", s.program)

	if !gl.Call("getProgramParameter", s.program, gl.Get("LINK_STATUS")).Bool() {
		return errors.New(gl.Call("getProgramInfoLog", s.program).String())
	}

	s.rotation = gl.Call("getUniformLocation", s.program, "rotation")
	s.scale = gl.Call("getUniformLocation", s.program, "scale")

	return nil
}

func (s *scene) close() {
	s.gl.Call("deleteRenderbuffer", s.depth)
	s.gl.Call("deleteBuffer", s.buffer)
	s.gl.Call("deleteProgram", s.program)
}

func (s *scene) draw(ctx gpu.Context, cam camera) error {
	gl := s.gl
	w, h := ctx.Target().Size()

	if s.width != w || s.height != h {
		gl.Call("bindRenderbuffer", renderbuffer, s.depth)
		gl.Call("renderbufferStorage", renderbuffer, gl.Get("DEPTH_COMPONENT16"), w, h)
		gl.Call("framebufferRenderbuffer", framebuffer, gl.Get("DEPTH_ATTACHMENT"), renderbuffer, s.depth)

		if gl.Call("checkFramebufferStatus", framebuffer).Int() != gl.Get("FRAMEBUFFER_COMPLETE").Int() {
			return errors.New("viewport: incomplete depth attachment")
		}

		s.width, s.height = w, h
	}

	gl.Call("enable", gl.Get("DEPTH_TEST"))
	gl.Call("clearColor", .095, .115, .15, 1)
	gl.Call("clear", 0x4100)
	gl.Call("useProgram", s.program)

	rot, scale := cam.rotation, cam.scale
	gl.Call("uniform4f", s.rotation, rot[0], rot[1], rot[2], rot[3])
	gl.Call("uniform2f", s.scale, scale[0], scale[1])

	gl.Call("bindBuffer", arrayBuffer, s.buffer)

	for i := range 2 {
		gl.Call("enableVertexAttribArray", i)
		gl.Call("vertexAttribPointer", i, 3, gl.Get("SHORT"), true, stride, i*6)
	}

	gl.Call("drawArrays", gl.Get("TRIANGLES"), 0, len(mesh)/stride)

	return nil
}
