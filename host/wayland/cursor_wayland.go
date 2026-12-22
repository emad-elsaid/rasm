//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Pointer cursor from the theme.

package wayland

import (
	"math"
	"os"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/hostutil"
	"github.com/rajveermalviya/go-wayland/wayland/cursor"
)

// applyCursor selects a pointer shape or a themed cursor.
func (h *hostState) applyCursor(win *Window) {
	if h.pointer == nil || h.pointerWin != win {
		return
	}

	win.mu.Lock()

	c := rasm.ClampI(win.cursor, 0, 12)
	win.mu.Unlock()

	if c == rasm.CursorNone {
		_ = h.pointer.SetCursor(h.pointerSerial, nil, 0, 0)

		return
	}

	if h.ensureCursorShape() {
		if err := h.cursorShapeDev.SetShape(h.pointerSerial, cursorShapeFor(c)); err != nil {
			debugLog("cursor shape: %v", err)
		}

		return
	}

	if !h.cursorThemeEnsure() {
		return
	}

	cur := h.cursorTheme.GetCursor(hostutil.CursorFor(c).Wayland)
	if cur == nil || len(cur.Images) == 0 {
		return
	}

	image := cur.Images[0]
	if image.Width > math.MaxInt32 || image.Height > math.MaxInt32 || image.HotspotX > math.MaxInt32 ||
		image.HotspotY > math.MaxInt32 {
		return
	}

	scale := coordinate(h.cursorScale)

	buf, err := image.GetBuffer()
	if err != nil {
		return
	}

	_ = h.cursorSurface.SetBufferScale(scale)
	_ = h.cursorSurface.Attach(buf, 0, 0)
	_ = h.cursorSurface.DamageBuffer(0, 0, int32(image.Width), int32(image.Height))
	_ = h.cursorSurface.Commit()
	_ = h.pointer.SetCursor(h.pointerSerial, h.cursorSurface,
		int32(image.HotspotX)/scale, int32(image.HotspotY)/scale)
}

func (h *hostState) cursorThemeEnsure() bool {
	if h.cursorTheme != nil {
		return h.cursorSurface != nil
	}

	size := 24

	if v := os.Getenv("XCURSOR_SIZE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			size = n
		}
	}

	theme, err := cursor.LoadTheme(os.Getenv("XCURSOR_THEME"), size*h.cursorScale, h.shm)
	if err != nil {
		debugLog("cursor theme: %v", err)

		return false
	}

	h.cursorTheme = theme

	s, err := h.compositor.CreateSurface()
	if err == nil {
		h.cursorSurface = s
	}

	return h.cursorTheme != nil && h.cursorSurface != nil
}

// SetCursor selects the pointer shape for this window.
func (w *Window) SetCursor(c int) {
	w.mu.Lock()

	w.cursor = c
	w.mu.Unlock()
	w.host.applyCursor(w)
}
