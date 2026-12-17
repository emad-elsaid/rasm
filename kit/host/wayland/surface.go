//go:build linux && !js

// The Wayland window as a kit presentation surface.
// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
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
func (w *Window) Present(_ []kit.Rect, r *gpu.Raster) {
	if r == nil || r == w.raster {
		w.host.presentRaster(w, false)
	}
}

var (
	_ kit.Surface    = (*Window)(nil)
	_ kit.HostWindow = (*Window)(nil)
)
