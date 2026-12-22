//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import (
	"fmt"
	"syscall/js"

	"github.com/emad-elsaid/rasm/gpu"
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
