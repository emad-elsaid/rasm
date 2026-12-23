//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import (
	"syscall/js"

	"github.com/emad-elsaid/rasm/gpu"
)

// Device borrows the canvas's WebGL context.
type Device struct{ b *Backend }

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
