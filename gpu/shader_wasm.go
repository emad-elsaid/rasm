// SPDX-License-Identifier: GPL-3.0-or-later

//go:build js && wasm

package gpu

import (
	"fmt"
	"syscall/js"
)

type webglShaderDriver struct {
	canvas   js.Value
	gl       js.Value
	programs map[string]*webglProgram
	raw      js.Value
	pixels   []byte
	width    int
	height   int
}

type webglProgram struct {
	value      js.Value
	resolution js.Value
	uniforms   map[string]js.Value
	err        error
}

func openShaderDriver(*Runtime) (shaderDriver, error) {
	var canvas js.Value

	offscreen := js.Global().Get("OffscreenCanvas")

	if offscreen.Type() == js.TypeFunction {
		canvas = offscreen.New(1, 1)
	} else {
		document := js.Global().Get("document")
		if !document.Truthy() {
			return nil, ErrShaderUnavailable
		}

		canvas = document.Call("createElement", "canvas")
	}

	gl := canvas.Call("getContext", "webgl2")
	if !gl.Truthy() {
		return nil, ErrShaderUnavailable
	}

	return &webglShaderDriver{canvas: canvas, gl: gl, programs: make(map[string]*webglProgram)}, nil
}

func (d *webglShaderDriver) draw(dst []byte, w, h int, source string, uniforms Uniforms) error {
	if d.gl.Call("isContextLost").Bool() {
		d.programs = make(map[string]*webglProgram)

		return ErrShaderUnavailable
	}

	program, ok := d.programs[source]
	if !ok {
		var err error

		program, err = d.compile(source)
		if err != nil {
			d.programs[source] = &webglProgram{err: err}

			return err
		}

		d.programs[source] = program
	}

	if !program.value.Truthy() {
		return program.err
	}

	d.resize(w, h)

	gl := d.gl
	gl.Call("viewport", 0, 0, w, h)
	gl.Call("useProgram", program.value)

	program.setUniforms(gl, w, h, uniforms)

	gl.Call("drawArrays", gl.Get("TRIANGLES"), 0, 3)
	gl.Call("readPixels", 0, 0, w, h, gl.Get("RGBA"), gl.Get("UNSIGNED_BYTE"), d.raw)
	js.CopyBytesToGo(d.pixels, d.raw)

	for y := range h {
		src := (h - 1 - y) * w * 4
		copy(dst[y*w*4:(y+1)*w*4], d.pixels[src:src+w*4])
	}

	return nil
}

func (program *webglProgram) setUniforms(gl js.Value, w, h int, uniforms Uniforms) {
	for name, location := range program.uniforms {
		if _, set := uniforms[name]; set || !location.Truthy() {
			continue
		}

		gl.Call("uniform1f", location, 0)
	}

	if program.resolution.Truthy() {
		gl.Call("uniform2f", program.resolution, float64(w), float64(h))
	}

	for name, value := range uniforms {
		location, found := program.uniforms[name]
		if !found {
			location = gl.Call("getUniformLocation", program.value, name)
			program.uniforms[name] = location
		}

		if location.Truthy() {
			gl.Call("uniform1f", location, value)
		}
	}
}

func (d *webglShaderDriver) resize(w, h int) {
	if d.width == w && d.height == h {
		return
	}

	d.canvas.Set("width", w)
	d.canvas.Set("height", h)

	d.width, d.height = w, h
	d.raw = js.Global().Get("Uint8Array").New(w * h * 4)
	d.pixels = make([]byte, w*h*4)
}

func (d *webglShaderDriver) compile(source string) (*webglProgram, error) {
	gl := d.gl

	vertex, err := compileWebGLShader(gl, gl.Get("VERTEX_SHADER").Int(), shaderVertex)
	if err != nil {
		return nil, fmt.Errorf("vertex shader: %w", err)
	}

	fragment, err := compileWebGLShader(gl, gl.Get("FRAGMENT_SHADER").Int(), source)
	if err != nil {
		gl.Call("deleteShader", vertex)

		return nil, fmt.Errorf("fragment shader: %w", err)
	}

	program := gl.Call("createProgram")
	gl.Call("attachShader", program, vertex)
	gl.Call("attachShader", program, fragment)
	gl.Call("linkProgram", program)
	gl.Call("deleteShader", vertex)
	gl.Call("deleteShader", fragment)

	if !gl.Call("getProgramParameter", program, gl.Get("LINK_STATUS")).Bool() {
		log := gl.Call("getProgramInfoLog", program).String()
		gl.Call("deleteProgram", program)

		return nil, fmt.Errorf("shader link failed: %s", log)
	}

	return &webglProgram{
		value:      program,
		resolution: gl.Call("getUniformLocation", program, "uResolution"),
		uniforms:   make(map[string]js.Value),
	}, nil
}

func compileWebGLShader(gl js.Value, kind int, source string) (js.Value, error) {
	shader := gl.Call("createShader", kind)
	gl.Call("shaderSource", shader, source)
	gl.Call("compileShader", shader)

	if !gl.Call("getShaderParameter", shader, gl.Get("COMPILE_STATUS")).Bool() {
		log := gl.Call("getShaderInfoLog", shader).String()
		gl.Call("deleteShader", shader)

		return js.Null(), fmt.Errorf("compile failed: %s", log)
	}

	return shader, nil
}

func (d *webglShaderDriver) close() {
	for _, program := range d.programs {
		if program.value.Truthy() {
			d.gl.Call("deleteProgram", program.value)
		}
	}
}
