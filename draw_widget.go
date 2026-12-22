// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// WidgetKind selects the standalone widget drawing routine.
type WidgetKind int

// Standalone widget kinds.
const (
	WidgetKindButton      WidgetKind = 1 + iota // push button, text centered
	WidgetKindToggle                            // toggle button, selected = on
	WidgetKindCheckbox                          // option box + text, selected = checked
	WidgetKindRadio                             // round option + text, selected = chosen
	WidgetKindNumber                            // number field with step arrows
	WidgetKindSlider                            // number slider, value = fill factor
	WidgetKindText                              // text field
	WidgetKindMenu                              // menu button with pulldown arrows
	WidgetKindPulldown                          // header pulldown
	WidgetKindMenuItem                          // menu row, text2 = shortcut
	WidgetKindListItem                          // list row
	WidgetKindSwatch                            // color swatch, color = rgba
	WidgetKindProgress                          // progress bar, value = factor
	WidgetKindTab                               // tab, selected = current
	WidgetKindPanelHeader                       // panel header: arrow + title, open
	WidgetKindDisclosure                        // tree row: triangle + text, open
	WidgetKindMenuBack                          // menu/popup backdrop with shadow
	WidgetKindTooltipBack                       // tooltip backdrop
	WidgetKindSeparator                         // separator line
	WidgetKindLabel                             // text alone at text rect
	WidgetKindArrow                             // button with a triangle
	WidgetKindBox                               // box backdrop
)

// Widget state flags.
const (
	WsHover      = 1 << 0
	WsPressed    = 1 << 1
	WsSelected   = 1 << 2
	WsDisabled   = 1 << 3
	WsEditing    = 1 << 4 // text being typed
	WsHoverLeft  = 1 << 5 // number field: over the left arrow
	WsHoverRight = 1 << 6
	WsMixed      = 1 << 7 // checkbox: indeterminate
	WsFlat       = 1 << 8 // no emboss: backdrop on hover only
	WsOpen       = 1 << 9 // panel header / tree row expanded
)

// AlignAuto uses the widget's default text alignment.
const AlignAuto = -1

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

// wsState converts standalone flags to renderer state.
func wsState(ws int) int {
	st := 0
	if ws&WsDisabled != 0 {
		st |= STDisabled
	} else if ws&WsHover != 0 {
		st |= STHover
	}

	if ws&(WsPressed|WsSelected) != 0 {
		st = (st &^ STHover) | STSelect
	}

	if ws&WsHoverLeft != 0 {
		st |= STHoverLeft
	}

	if ws&WsHoverRight != 0 {
		st |= STHoverRight
	}

	if ws&WsMixed != 0 {
		st |= STIndeterminate
	}

	if ws&WsFlat != 0 {
		st |= STNoEmboss
	}

	return st
}

// wdRect rounds both endpoints of a floating-point rectangle.
func wdRect(f [4]float32) Rect {
	x0 := IRound(f[0])
	y0 := IRound(f[1])

	return Rect{x0, y0, IRound(f[0] + f[2]), IRound(f[1] + f[3])}
}

// wdOwnTextRect returns the bounds used by wdTextAt.
func wdOwnTextRect(w *WidgetSpec, fallback Rect) Rect {
	if w.TextRect[2] > 0 {
		return wdRect(w.TextRect)
	}

	return fallback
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
