//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package gl

import (
	"github.com/emad-elsaid/rasm/gpu"
)

// Context lends a bound RGBA framebuffer with a full-size viewport for one callback.
type Context struct {
	target  gpu.Target
	surface *surface
}

// Device returns the owner of the shared context.
func (c *Context) Device() gpu.Device {
	return c.target.Device()
}

// Target returns the attachment being rendered.
func (c *Context) Target() gpu.Target {
	return c.target
}

// Framebuffer returns the borrowed framebuffer name.
func (c *Context) Framebuffer() uint32 {
	return c.surface.fb
}

// Texture returns the borrowed GL_TEXTURE_2D color attachment.
func (c *Context) Texture() uint32 {
	return c.surface.tex
}
