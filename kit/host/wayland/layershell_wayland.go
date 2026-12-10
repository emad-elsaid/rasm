//go:build linux && !js

// Hand-written zwlr_layer_shell_v1 / zwlr_layer_surface_v1 bindings: the
// pinned client ships no wlr-layer-shell protocol. Wire format follows
// wlr-layer-shell-unstable-v1 (version 4).
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
)

// zwlr_layer_shell_v1.layer
const (
	layerBackground uint32 = 0
	layerBottom     uint32 = 1
	layerTop        uint32 = 2
	layerOverlay    uint32 = 3
)

// zwlr_layer_surface_v1.anchor bits (the kit's AnchorN/S/W/E).
const (
	layerAnchorTop    = 1
	layerAnchorBottom = 2
	layerAnchorLeft   = 4
	layerAnchorRight  = 8
)

// layerShell is zwlr_layer_shell_v1; it has no events.
type layerShell struct {
	wl.BaseProxy
	h *hostState
}

func (s *layerShell) Dispatch(uint32, int, []byte) {}

// layerSurface is zwlr_layer_surface_v1. configure/closed arrive by id.
type layerSurface struct {
	wl.BaseProxy
	h   *hostState
	win *Window
}

// encodeLayerSurface is get_layer_surface: id, surface, output(NULL), layer,
// namespace.
func encodeLayerSurface(shellID, surfaceID, layerSurfaceID, layer uint32, namespace string) []byte {
	strLen := len(namespace) + 1
	pad := (strLen + 3) &^ 3
	total := 8 + 4 + 4 + 4 + 4 + 4 + pad
	buf := make([]byte, total)
	wl.PutUint32(buf[0:], shellID)
	wl.PutUint32(buf[4:], uint32(total<<16)|0)
	wl.PutUint32(buf[8:], layerSurfaceID)
	wl.PutUint32(buf[12:], surfaceID)
	wl.PutUint32(buf[16:], 0) // NULL output: the compositor picks one
	wl.PutUint32(buf[20:], layer)
	wl.PutUint32(buf[24:], uint32(strLen))
	copy(buf[28:], namespace)
	return buf
}

// getLayerSurface is zwlr_layer_shell_v1.get_layer_surface.
func (s *layerShell) getLayerSurface(win *Window, surface *wl.Surface, layer uint32, namespace string) (*layerSurface, error) {
	ls := &layerSurface{h: s.h, win: win}
	s.Context().Register(ls)
	buf := encodeLayerSurface(s.ID(), surface.ID(), ls.ID(), layer, namespace)
	if err := s.Context().WriteMsg(buf, nil); err != nil {
		s.Context().Unregister(ls)
		return nil, err
	}
	return ls, nil
}

func (ls *layerSurface) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // configure(serial, width, height)
		serial := wl.Uint32(data[0:])
		width := wl.Uint32(data[4:])
		height := wl.Uint32(data[8:])
		ls.h.post(func() { ls.h.layerConfigure(ls, serial, width, height) })
	case 1: // closed
		ls.h.post(func() { ls.h.layerClosed(ls) })
	}
}

// setSize is set_size.
func (ls *layerSurface) setSize(w, h uint32) error {
	if ls.Context() == nil {
		return nil
	}
	return writeIDs(ls, 0, w, h)
}

// setAnchor is set_anchor.
func (ls *layerSurface) setAnchor(a uint32) error {
	if ls.Context() == nil {
		return nil
	}
	return writeIDs(ls, 1, a)
}

// setExclusiveZone is set_exclusive_zone.
func (ls *layerSurface) setExclusiveZone(z int32) error {
	if ls.Context() == nil {
		return nil
	}
	return writeIDs(ls, 2, uint32(z))
}

// setKeyboardInteractivity is set_keyboard_interactivity.
func (ls *layerSurface) setKeyboardInteractivity(k uint32) error {
	if ls.Context() == nil {
		return nil
	}
	return writeIDs(ls, 4, k)
}

// ackConfigure is ack_configure.
func (ls *layerSurface) ackConfigure(serial uint32) error {
	if ls.Context() == nil {
		return nil
	}
	return writeIDs(ls, 6, serial)
}

// setLayer is set_layer (since version 2).
func (ls *layerSurface) setLayer(l uint32) error {
	if ls.Context() == nil {
		return nil
	}
	return writeIDs(ls, 8, l)
}

// destroy is zwlr_layer_surface_v1.destroy.
func (ls *layerSurface) destroy() {
	if ls.Context() == nil {
		return
	}
	_ = writeIDs(ls, 7)
	ls.Context().Unregister(ls)
}

// layerConfigure is layer_configure: ack, size, mapped.
func (h *hostState) layerConfigure(ls *layerSurface, serial, width, height uint32) {
	win := ls.win
	_ = ls.ackConfigure(serial)
	win.configureSize(int32(width), int32(height))
	win.mu.Lock()
	win.configured = true
	win.renderPending = true
	win.mu.Unlock()
}

// layerClosed is layer_closed.
func (h *hostState) layerClosed(ls *layerSurface) {
	win := ls.win
	win.mu.Lock()
	current := win.open && win.layerSurf == ls
	win.mu.Unlock()
	if current {
		h.closeRequested(win)
	}
}

// layerPlace is layer_place: size, anchor and exclusive zone. An axis
// anchored at both edges takes the output's size (0).
func (w *Window) layerPlace() {
	w.mu.Lock()
	ls := w.layerSurf
	a, lw, lh, exclusive := w.anchor, w.lw, w.lh, w.exclusive
	w.mu.Unlock()
	if ls == nil {
		return
	}
	ww, hh := layerSize(a, lw, lh)
	_ = ls.setSize(ww, hh)
	_ = ls.setAnchor(uint32(a) & 15)
	_ = ls.setExclusiveZone(int32(exclusive))
}

// layerSize is layer_place's size: 0 (compositor-chosen) on a doubly
// anchored axis.
func layerSize(a, lw, lh int) (uint32, uint32) {
	fillX := a&layerAnchorLeft != 0 && a&layerAnchorRight != 0
	fillY := a&layerAnchorTop != 0 && a&layerAnchorBottom != 0
	ww, hh := uint32(lw), uint32(lh)
	if fillX {
		ww = 0
	}
	if fillY {
		hh = 0
	}
	return ww, hh
}
