//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import (
	"fmt"
	"syscall/js"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

const glFramebuffer = 0x8d40

// Device borrows the canvas's WebGL context.
type Device struct{ b *Backend }

// Context lends the bound widget framebuffer for one callback.
type Context struct {
	target  gpu.Target
	surface *surface
}

type surface struct {
	b       *Backend
	tex, fb js.Value
}

// Backend identifies the native command API.
func (d *Device) Backend() string {
	return "webgl"
}

// Handle returns the borrowed WebGLRenderingContext or WebGL2RenderingContext.
func (d *Device) Handle() js.Value {
	return d.b.gl
}

// NewTarget creates a sampleable RGBA color attachment in physical pixels.
func (d *Device) NewTarget(w, h int) (gpu.Target, error) {
	return d.b.targets.NewTarget(w, h)
}

// Retire drops application references after submission; WebGL retains in-flight resources.
func (d *Device) Retire(fn func()) {
	d.b.targets.Retire(fn)
}

// OnClose registers cleanup even when the canvas context has been lost.
func (d *Device) OnClose(fn func()) func() {
	return d.b.targets.OnClose(fn)
}

// Device returns the owner of this framebuffer.
func (c *Context) Device() gpu.Device {
	return c.target.Device()
}

// Target returns the attachment being rendered.
func (c *Context) Target() gpu.Target {
	return c.target
}

// GL returns the active WebGL context.
func (c *Context) GL() js.Value {
	return c.surface.b.gl
}

// Framebuffer returns the borrowed WebGLFramebuffer.
func (c *Context) Framebuffer() js.Value {
	return c.surface.fb
}

// Texture returns the borrowed WebGLTexture color attachment.
func (c *Context) Texture() js.Value {
	return c.surface.tex
}

func (b *Backend) newSurface(w, h int) (frame.Surface, error) {
	gl := b.gl
	s := &surface{b: b, tex: b.newTexture(false), fb: gl.Call("createFramebuffer")}

	if !s.fb.Truthy() || !s.tex.Truthy() {
		s.Release()

		return nil, gpu.ErrTarget
	}

	gl.Call("texImage2D", glTexture2D, 0, glRGBA, w, h, 0, glRGBA, glUnsignedByte, js.Null())
	gl.Call("bindTexture", glTexture2D, js.Null())
	gl.Call("bindFramebuffer", glFramebuffer, s.fb)

	defer gl.Call("bindFramebuffer", glFramebuffer, js.Null())

	gl.Call("framebufferTexture2D", glFramebuffer, 0x8ce0, glTexture2D, s.tex, 0)

	if status := gl.Call("checkFramebufferStatus", glFramebuffer).Int(); status != 0x8cd5 {
		s.Release()

		return nil, fmt.Errorf("webgl: widget framebuffer %#x", status)
	}

	return s, nil
}

func (s *surface) Render(t gpu.Target, fn gpu.RenderFunc) error {
	gl := s.b.gl
	defer s.b.restoreUI()

	w, h := t.Size()

	gl.Call("bindFramebuffer", glFramebuffer, s.fb)
	gl.Call("viewport", 0, 0, w, h)
	gl.Call("disable", glScissorTest)

	err := fn(&Context{t, s})
	for code := gl.Call("getError").Int(); code != 0; code = gl.Call("getError").Int() {
		if err == nil {
			err = fmt.Errorf("webgl: widget render: %#x", code)
		}
	}

	return err
}

func (s *surface) Release() {
	s.b.gl.Call("deleteFramebuffer", s.fb)
	s.b.gl.Call("deleteTexture", s.tex)
}

func (b *Backend) restoreUI() {
	gl := b.gl
	gl.Call("bindFramebuffer", glFramebuffer, js.Null())
	gl.Call("colorMask", true, true, true, true)
	gl.Call("disable", 0x0b90)
	gl.Call("disable", 0x80a0)
	gl.Call("disable", 0x809e)
	gl.Call("disable", glScissorTest)

	b.scissorOn = false

	gl.Call("pixelStorei", glUnpackFlipY, false)
	gl.Call("pixelStorei", glUnpackPremultiply, false)
	gl.Call("pixelStorei", 0x0cf5, 4)
	b.restoreAttributes()

	if b.webgl2 {
		gl.Call("bindSampler", 0, js.Null())
		gl.Call("disable", 0x8c89)
		gl.Call("bindBuffer", 0x88ec, js.Null())
		gl.Call("bindBuffer", 0x88eb, js.Null())

		for _, key := range []int{0x0cf2, 0x0cf3, 0x0cf4, 0x806d, 0x806e} {
			gl.Call("pixelStorei", key, 0)
		}
	}

	b.bindProgram()
	gl.Call("viewport", 0, 0, b.fbW, b.fbH)
	gl.Call("uniform2f", b.viewLoc, b.fbW, b.fbH)
}

func (b *Backend) restoreAttributes() {
	gl := b.gl
	api, method := gl, "vertexAttribDivisor"

	if b.webgl2 {
		gl.Call("bindVertexArray", js.Null())
	} else {
		if vao := gl.Call("getExtension", "OES_vertex_array_object"); vao.Truthy() {
			vao.Call("bindVertexArrayOES", js.Null())
		}

		api, method = gl.Call("getExtension", "ANGLE_instanced_arrays"), "vertexAttribDivisorANGLE"
		if !api.Truthy() {
			return
		}
	}

	for _, name := range []string{"a_pos", "a_col", "a_uv"} {
		if loc := gl.Call("getAttribLocation", b.prog, name).Int(); loc >= 0 {
			api.Call(method, loc, 0)
		}
	}
}
