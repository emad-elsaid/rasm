// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu"
)

// Context records widget commands on an isolated deferred context.
type Context struct {
	target  gpu.Target
	surface *surface
}

// Device returns the owner of the deferred context.
func (c *Context) Device() gpu.Device {
	return c.target.Device()
}

// Target returns the attachment being rendered.
func (c *Context) Target() gpu.Target {
	return c.target
}

// DeviceContext returns a borrowed ID3D11DeviceContext with the color view and viewport set.
func (c *Context) DeviceContext() uintptr {
	return uintptr(unsafe.Pointer(c.surface.b.deferred))
}

// RenderTargetView returns the borrowed ID3D11RenderTargetView pointer.
func (c *Context) RenderTargetView() uintptr {
	return uintptr(unsafe.Pointer(c.surface.view))
}

// Texture returns the borrowed ID3D11Texture2D pointer.
func (c *Context) Texture() uintptr {
	return uintptr(unsafe.Pointer(c.surface.tex))
}
