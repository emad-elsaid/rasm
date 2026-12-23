//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm/gpu"
)

// Device borrows the presenter's Metal device.
type Device struct{ b *Backend }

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
