//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"errors"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/internal/frame"
)

// Device borrows the presenter's Metal device.
type Device struct{ b *Backend }

// Context exposes a command buffer and a private BGRA8 UNORM attachment.
type Context struct {
	target       gpu.Target
	cmd, texture objc.ID
}

type surface struct {
	b  *Backend
	id objc.ID
}

// Backend identifies the native command API.
func (d *Device) Backend() string {
	return "metal"
}

// Handle returns the borrowed MTLDevice.
func (d *Device) Handle() objc.ID {
	return d.b.device
}

// NewTarget creates a sampleable color attachment in physical pixels.
func (d *Device) NewTarget(w, h int) (gpu.Target, error) {
	return d.b.targets.NewTarget(w, h)
}

// Retire releases user resources after submitted commands finish.
func (d *Device) Retire(fn func()) {
	d.b.targets.Retire(fn)
}

// OnClose registers cleanup before the native device is released.
func (d *Device) OnClose(fn func()) func() {
	return d.b.targets.OnClose(fn)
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

func (b *Backend) newSurface(w, h int) (frame.Surface, error) {
	id := b.newTexture(w, h, bgra8)
	if id == 0 {
		return nil, errors.New("metal: cannot allocate widget texture")
	}

	return &surface{b, id}, nil
}

func (s *surface) Render(t gpu.Target, fn gpu.RenderFunc) error {
	defer pool()()
	cmd := send(s.b.queue, "commandBuffer")
	if cmd == 0 {
		return errors.New("metal: no widget command buffer")
	}
	if err := fn(&Context{t, cmd, s.id}); err != nil {
		return err
	}

	return submit(cmd)
}

func (s *surface) Release() {
	send(s.id, "release")
}
