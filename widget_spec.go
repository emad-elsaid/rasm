// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// WidgetSpec describes the appearance and placement of a standalone widget.
type WidgetSpec struct {
	Kind     WidgetKind
	State    int
	Corners  int
	Align    int
	Rect     [4]float32 // x, y, width, height
	Clip     [4]float32 // x0, y0, x1, y1; x1 <= x0 disables clipping
	TextRect [4]float32 // x, y, width, height; nonpositive width uses default placement
	Value    float32    // slider/progress factor; menu item 1/2 check off/on, 3 submenu; arrow direction
	Color    [4]float32 // swatch color; label text color (alpha < 0: theme, 0: no text)
	Aux      [4]float32 // disclosure triangle center x; menu item check box center
	Text     string     // label (may be empty)
	Text2    string     // number/slider value text; menu item shortcut
}

func (w *WidgetSpec) textAlign(fallback int) int {
	if w.Align < 0 {
		return fallback
	}

	return w.Align
}

func (w *WidgetSpec) textColor(c [4]uint8) [4]uint8 {
	if w.State&WsDisabled != 0 {
		c[3] /= 2
	}

	return c
}
