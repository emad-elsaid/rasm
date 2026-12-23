// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"github.com/emad-elsaid/rasm/gpu"
)

// Context lends a recording primary command buffer and an RGBA8 UNORM image in GENERAL layout.
type Context struct {
	target  gpu.Target
	surface *surface
}

// Device returns the owner of the command buffer.
func (c *Context) Device() gpu.Device {
	return c.target.Device()
}

// Target returns the attachment being rendered.
func (c *Context) Target() gpu.Target {
	return c.target
}

// CommandBuffer returns a recording VkCommandBuffer; leave it open and outside a render pass.
func (c *Context) CommandBuffer() uint64 {
	return c.surface.b.cmd
}

// Image returns the borrowed VkImage; restore GENERAL before returning.
func (c *Context) Image() uint64 {
	return c.surface.tex.image
}

// ImageView returns the color view for mip zero and layer zero.
func (c *Context) ImageView() uint64 {
	return c.surface.tex.view
}
