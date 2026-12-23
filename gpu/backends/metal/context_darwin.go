//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm/gpu"
)

// Context exposes a command buffer and a private BGRA8 UNORM attachment.
type Context struct {
	target       gpu.Target
	cmd, texture objc.ID
}

// Device returns the command buffer's owner.
func (c *Context) Device() gpu.Device {
	return c.target.Device()
}

// Target returns the attachment being rendered.
func (c *Context) Target() gpu.Target {
	return c.target
}

// CommandBuffer returns a borrowed MTLCommandBuffer; end encoders but do not commit.
func (c *Context) CommandBuffer() objc.ID {
	return c.cmd
}

// Texture returns the borrowed MTLTexture to use as a color attachment.
func (c *Context) Texture() objc.ID {
	return c.texture
}
