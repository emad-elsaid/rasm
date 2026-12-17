//go:build linux && !js

// Pointer cursor from the theme.
// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"os"
	"strconv"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/hostutil"
	"github.com/rajveermalviya/go-wayland/wayland/cursor"
)

// applyCursor is apply_cursor: xcursor names, as GHOST_SystemWayland's table.
func (h *hostState) applyCursor(win *Window) {
	if h.pointer == nil || h.pointerWin != win {
		return
	}
	win.mu.Lock()
	c := kit.ClampI(win.cursor, 0, 12)
	win.mu.Unlock()
	if c == kit.CursorNone {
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
	buf, err := image.GetBuffer()
	if err != nil {
		return
	}
	_ = h.cursorSurface.SetBufferScale(int32(h.cursorScale))
	_ = h.cursorSurface.Attach(buf, 0, 0)
	_ = h.cursorSurface.DamageBuffer(0, 0, int32(image.Width), int32(image.Height))
	_ = h.cursorSurface.Commit()
	_ = h.pointer.SetCursor(h.pointerSerial, h.cursorSurface,
		int32(image.HotspotX)/int32(h.cursorScale), int32(image.HotspotY)/int32(h.cursorScale))
}

// cursorThemeEnsure is cursor_theme_ensure.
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
