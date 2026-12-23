//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import (
	"syscall/js"

	"github.com/emad-elsaid/rasm/gpu"
)

// Context lends the bound widget framebuffer for one callback.
type Context struct {
	target  gpu.Target
	surface *surface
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
