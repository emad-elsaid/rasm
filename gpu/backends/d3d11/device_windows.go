// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu"
)

// Device borrows the D3D11 device used by the window.
type Device struct{ b *Backend }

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
