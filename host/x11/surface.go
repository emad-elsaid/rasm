//go:build linux

// The X11 window as a Rasm presentation surface.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
)

// Size is the window size in device pixels.
func (w *Window) Size() (int, int) {
	return w.GetSize()
}

// Resize changes the window size.
func (w *Window) Resize(width, height int) {
	w.SetSize(width, height)
}

// Present presents the window's current damage.
func (w *Window) Present(_ []rasm.Rect, r *gpu.Raster) error {
	if r != nil && r != w.raster {
		return nil
	}

	err := w.presentFrame(false)
	if err != nil {
		w.gpuFailed()
	}

	return err
}

var (
	_ rasm.Surface    = (*Window)(nil)
	_ rasm.HostWindow = (*Window)(nil)
)
