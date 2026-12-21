// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

// Device borrows the D3D11 device used by the window.
type Device struct{ b *Backend }

// Context records widget commands on an isolated deferred context.
type Context struct {
	target  gpu.Target
	surface *surface
}

type surface struct {
	b                 *Backend
	tex, view, sample *object
}

// Backend identifies the native command API.
func (d *Device) Backend() string {
	return "d3d11"
}

// Handle returns the borrowed ID3D11Device pointer.
func (d *Device) Handle() uintptr {
	return uintptr(unsafe.Pointer(d.b.device))
}

// NewTarget creates a BGRA8 UNORM color attachment in physical pixels.
func (d *Device) NewTarget(w, h int) (gpu.Target, error) {
	return d.b.targets.NewTarget(w, h)
}

// Retire drops application references after submission; Direct3D retains in-flight resources.
func (d *Device) Retire(fn func()) {
	d.b.targets.Retire(fn)
}

// OnClose registers cleanup before the native device is released.
func (d *Device) OnClose(fn func()) func() {
	return d.b.targets.OnClose(fn)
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

func (b *Backend) newSurface(w, h int) (frame.Surface, error) {
	if b.deferred == nil {
		hr := b.device.call(27, 0, uintptr(unsafe.Pointer(&b.deferred)))
		if err := check("create deferred context", hr); err != nil {
			return nil, err
		}
	}

	s := &surface{b: b}
	desc := surfaceDesc(w, h, bgra8)

	desc.bind = 0x20 | 8

	hr := b.device.call(5, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&s.tex)))

	if err := check("create widget texture", hr); err != nil {
		return nil, err
	}

	hr = b.device.call(9, uintptr(unsafe.Pointer(s.tex)), 0, uintptr(unsafe.Pointer(&s.view)))
	if err := check("create widget color view", hr); err != nil {
		s.Release()

		return nil, err
	}

	hr = b.device.call(7, uintptr(unsafe.Pointer(s.tex)), 0, uintptr(unsafe.Pointer(&s.sample)))
	if err := check("create widget sampling view", hr); err != nil {
		s.Release()

		return nil, err
	}

	return s, nil
}

func (s *surface) Render(t gpu.Target, fn gpu.RenderFunc) (err error) {
	const finishCommandList, executeCommandList = 114, 58

	d := s.b.deferred
	w, h := t.Size()
	viewport := [6]float32{0, 0, float32(w), float32(h), 0, 1}
	d.call(rsSetViewports, 1, uintptr(unsafe.Pointer(&viewport)))
	d.call(omSetRenderTargets, 1, uintptr(unsafe.Pointer(&s.view)), 0)

	var commands *object

	complete := false

	defer func() {
		hr := d.call(finishCommandList, 0, uintptr(unsafe.Pointer(&commands)))
		defer commands.release()

		if !complete {
			return
		}

		if err = check("finish widget commands", hr); err == nil {
			s.b.context.call(executeCommandList, uintptr(unsafe.Pointer(commands)), 1)
		}
	}()

	err = fn(&Context{t, s})
	complete = err == nil

	return err
}

func (s *surface) Release() {
	s.sample.release()
	s.view.release()
	s.tex.release()
}
