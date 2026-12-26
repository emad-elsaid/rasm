//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package gl

import (
	"github.com/emad-elsaid/rasm/gpu"
)

// Device provides a GLES context sharing textures with the UI but isolated from its state.
type Device struct{ b *Backend }

// Backend identifies the native command API.
func (d *Device) Backend() string {
	return "gl"
}

// Handle returns the borrowed EGL context after the first target allocation.
func (d *Device) Handle() uintptr {
	if d.b.closed && !d.b.closingWidget {
		return 0
	}

	return d.b.widgetContext
}

// ProcAddr resolves an OpenGL ES function for use during rendering.
func (d *Device) ProcAddr(name string) uintptr {
	if d.b.closed && !d.b.closingWidget {
		return 0
	}

	return d.b.egl.api.getProcAddress(name)
}

// NewTarget creates a framebuffer with a sampleable color texture.
func (d *Device) NewTarget(w, h int) (gpu.Target, error) {
	return d.b.targets.NewTarget(w, h)
}

// Retire runs cleanup with the widget context current before its destruction.
func (d *Device) Retire(fn func()) {
	if fn == nil || d.b.widgetContext == 0 {
		return
	}

	d.b.targets.Retire(func() { d.b.releaseWidget(fn) })
}

// OnClose runs with the widget context current, or Handle zero if unavailable.
func (d *Device) OnClose(fn func()) func() {
	return d.b.targets.OnClose(fn)
}
