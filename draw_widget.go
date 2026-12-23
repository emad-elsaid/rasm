// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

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
func wdRect(f [4]float32) image.Rectangle {
	x0 := scalar.IRound(f[0])
	y0 := scalar.IRound(f[1])

	return image.Rectangle{Min: image.Pt(x0, y0), Max: image.Pt(scalar.IRound(f[0]+f[2]), scalar.IRound(f[1]+f[3]))}
}

// wdOwnTextRect returns the bounds used by wdTextAt.
func wdOwnTextRect(w *WidgetSpec, fallback image.Rectangle) image.Rectangle {
	if w.TextRect[2] > 0 {
		return wdRect(w.TextRect)
	}

	return fallback
}
