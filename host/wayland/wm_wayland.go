//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Window manager requests and queries (WM, WMGet).

package wayland

import (
	xdg "github.com/rajveermalviya/go-wayland/wayland/stable/xdg-shell"

	"github.com/emad-elsaid/rasm"
)

// WM applies supported window requests, including size limits, state changes and interactive moves.
func (w *Window) WM(key string, a, b float64) {
	if w == nil {
		return
	}

	w.mu.Lock()

	open, tl := w.open, w.toplevel
	rscale := float64(w.rscale)
	w.mu.Unlock()

	if !open {
		return
	}

	if rscale <= 0 {
		rscale = 1
	}

	switch key {
	case "state":
		w.host.setHidden(w, a == 2) // 2: withdrawn
	case "layer":
		w.changeLayer(a, b)

	case "anchor":
		w.changeAnchor(a, b)

	case "override":
		w.mu.Lock()

		w.frameless = a != 0
		w.mu.Unlock()

		if w.decoration != nil {
			w.setFrame()
		}
	case "move":
		buttons := w.host.buttons
		if tl != nil && w.host.seat != nil {
			_ = tl.Move(w.host.seat, w.host.lastSerial())
			if buttons&rasm.Button1 != 0 { // the compositor has the pointer
				w.host.buttons &^= rasm.Button1
				rasm.CancelPress(w.ctx, 0)
			}
		}
	case "transparent":
		w.changeTransparency(a != 0)
	}

	if tl == nil {
		return
	}

	applyToplevel(tl, key, a, b, rscale)
}

func applyToplevel(tl *xdg.Toplevel, key string, a, b, rscale float64) {
	switch key {
	case "minsize":
		_ = tl.SetMinSize(int32(a/rscale), int32(b/rscale))
	case "maxsize":
		_ = tl.SetMaxSize(int32(a/rscale), int32(b/rscale))
	case "state":
		switch int(a) {
		case 1:
			_ = tl.SetMinimized()
		case 3:
			_ = tl.SetMaximized()
		case 0:
			_ = tl.UnsetMaximized()
		}
	}
}

func (w *Window) changeTransparency(want bool) {
	if want != w.raster.Alpha() {
		w.raster.SetAlpha(want)
		w.bufs[0].destroy() // new buffers in the other format
		w.bufs[1].destroy()
		w.mu.Lock()

		w.full = true
		w.renderPending = true
		w.mu.Unlock()
	}
}

func (w *Window) changeAnchor(a, b float64) {
	w.mu.Lock()

	w.anchor = int(a) & 15
	w.exclusive = int(b)

	ls := w.layerSurf
	surface := w.surface
	w.mu.Unlock()

	if ls != nil {
		w.layerPlace()

		if surface != nil {
			_ = surface.Commit()
		}
	}
}

func (w *Window) changeLayer(a, b float64) {
	// a wl_surface keeps its first role: a new role needs a new surface
	w.mu.Lock()

	shown := !w.hidden
	w.mu.Unlock()

	w.host.setHidden(w, true)
	w.surfaceExtensionsDestroy()

	w.mu.Lock()

	surface := w.surface

	w.surface = nil
	w.mu.Unlock()

	if surface != nil {
		_ = surface.Destroy()
	}

	w.mu.Lock()

	w.layer = min(max(int(a), -1), 3)
	w.layerOn = w.layer >= 0
	w.keyboard = min(max(int(b), 0), 2)
	w.mu.Unlock()
	w.host.surfaceCreate(w)

	if shown {
		w.host.setHidden(w, false)
	}
}

// WMGet queries screen size, scale, surface-relative pointer position, layer or state.
func (w *Window) WMGet(key string) (float64, float64, bool) {
	switch key {
	case "screen":
		if w == nil || w.host == nil || len(w.host.outputs) == 0 {
			return 0, 0, false
		}

		return float64(w.host.outputs[0].w), float64(w.host.outputs[0].h), true
	case "scale":
		if w == nil {
			return 1, 1, true
		}

		w.mu.Lock()

		scale := w.uiScale
		w.mu.Unlock()

		return float64(scale), float64(scale), true
	case "pointer": // Wayland gives no global position: the window's own
		if w == nil || w.host == nil || w.host.pointerWin == nil {
			return 0, 0, false
		}

		return w.host.px, w.host.py, true
	case "layer": // the compositor has layer-shell; the window's layer
		layer := -1

		if w != nil {
			w.mu.Lock()

			if w.layerOn {
				layer = w.layer
			}

			w.mu.Unlock()
		}

		has := 0.0
		if w != nil && w.host != nil && w.host.layerShell != nil {
			has = 1
		}

		return has, float64(layer), true
	case "state": // maximized (3) from the configure
		if w == nil {
			return 0, 0, false
		}

		w.mu.Lock()

		m := w.maximized
		w.mu.Unlock()

		if m {
			return 3, 0, true
		}

		return 0, 0, true
	}

	return 0, 0, false // "pos": not available to a Wayland client
}
