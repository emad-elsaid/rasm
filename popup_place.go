// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Placed is a popup class's ext data carrying its placement.
type Placed interface{ Placement() *PopupPlacement }

// FullWindowPopup is ext data of a popup that fills the window (pie menus).
type FullWindowPopup interface{ FullWindow() }

// PlaceNone marks an unset coordinate and tells OpenPie to use the pointer position.
const PlaceNone = -100000

// IsFullWindowPopup reports whether n is a popup that fills the window.
func IsFullWindowPopup(widget Widget) bool {
	n := BaseOf(widget)
	_, ok := n.widget.(FullWindowPopup)

	return ok
}

// PopupPlaceOf returns the widget's placement settings or nil if it does not implement Placed.
func PopupPlaceOf(widget Widget) *PopupPlacement {
	n := BaseOf(widget)
	if p, ok := n.widget.(Placed); ok {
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
		Layout(p, rd, Tight(winW, winH)).At(rd, 0, 0)

		return
	}

	pl := PopupPlaceOf(p)
	if pl == nil {
		return
	}

	w := Layout(p, rd, Loose(0)).PreferredWidth
	o := p.parent

	if pl.SideX == PlaceNone && pl.AtX == PlaceNone && o != nil {
		w = max(w, float32(o.Box().W))
	}

	if pl.FitWindow {
		w = min(w, max(0, winW))
	}

	_, h := Layout(p, rd, Loose(w)).Preferred()

	var x, y float32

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

	case o != nil: // below the owner; flipped above when there is no room
		x = max(0, min(float32(o.Box().X), winW-w))
		y = float32(o.Box().Y) + float32(o.Box().H)

		if y+h > winH && float32(o.Box().Y) >= h {
			y = float32(o.Box().Y) - h
		}
	}

	if pl.FitWindow {
		h = min(h, max(0, winH))
		x, y = max(0, min(x, winW-w)), max(0, min(y, winH-h))
	}

	Layout(p, rd, Tight(w, h)).At(rd, x, y)
}
