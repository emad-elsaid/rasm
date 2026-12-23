// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// PlaceNone marks an unset coordinate and tells OpenPie to use the pointer position.
const PlaceNone = -100000

// Placed is a popup class's ext data carrying its placement.
type Placed interface{ Placement() *PopupPlacement }

// FullWindowPopup is ext data of a popup that fills the window (pie menus).
type FullWindowPopup interface{ FullWindow() }

// IsFullWindowPopup reports whether n is a popup that fills the window.
func IsFullWindowPopup(widget Widget) bool {
	n := BaseOf(widget)
	_, ok := n.Widget.(FullWindowPopup)

	return ok
}

// PopupPlaceOf returns the widget's placement settings or nil if it does not implement Placed.
func PopupPlaceOf(widget Widget) *PopupPlacement {
	n := BaseOf(widget)
	if p, ok := n.Widget.(Placed); ok {
		return p.Placement()
	}

	return nil
}

// PopupPlace measures and positions a popup on screen.
func PopupPlace(widget Widget, width, height int) {
	winW, winH := float32(width), float32(height)
	p := BaseOf(widget)
	rd := CtxRenderer(p.Ctx())

	if IsFullWindowPopup(p) {
		Arrange(p, 0, 0, winW, winH, rd)

		return
	}

	pl := PopupPlaceOf(p)
	if pl == nil {
		return
	}

	w, h := Natural(p, rd)

	var x, y float32

	o := p.Parent

	switch {
	case pl.SideX != PlaceNone: // submenu beside its row
		if float32(pl.SideX)+w <= winW {
			x = float32(pl.SideX)
		} else {
			x = max(0, float32(pl.SideXL)-w)
		}

		y = max(0, min(float32(pl.SideY), winH-h))
	case pl.AtX != PlaceNone: // at a point (context menus)
		x = max(0, min(float32(pl.AtX), winW-w))
		y = float32(pl.AtY)

		if y+h > winH {
			y = max(0, y-h)
		}

	default: // below the owner; flipped above when there is no room
		if o != nil {
			w = max(w, float32(o.W))
		}

		var ox, oy, oh float32

		if o != nil {
			ox, oy, oh = float32(o.X), float32(o.Y), float32(o.H)
		}

		y = oy + oh
		if y+h > winH && oy-h >= 0 {
			y = oy - h
		}

		x = max(0, min(ox, winW-w))
	}

	if pl.FitWindow {
		w, h = min(w, max(0, winW)), min(h, max(0, winH))
		x, y = max(0, min(x, winW-w)), max(0, min(y, winH-h))
	}

	Arrange(p, x, y, w, h, rd)
}
