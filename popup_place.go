// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// PlaceNone marks an unset coordinate and tells OpenPie to use the pointer position.
const PlaceNone = -100000

// PopupPlacement positions a popup at a point, beside a menu row or by default below its owner.
type PopupPlacement struct {
	AtX, AtY     int
	SideX, SideY int
	SideXL       int
	FitWindow    bool // The popup handles overflow within a smaller viewport.
	CaptureKeys  bool // Route keys to the top popup while retaining editor focus.
}

// Reset marks every placement field unset.
func (pl *PopupPlacement) Reset() {
	pl.AtX, pl.AtY = PlaceNone, PlaceNone
	pl.SideX, pl.SideY, pl.SideXL = PlaceNone, PlaceNone, PlaceNone
}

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
func PopupPlace(widget Widget, winW, winH int) {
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

	var x, y int

	o := p.Parent

	switch {
	case pl.SideX != PlaceNone: // submenu beside its row
		if pl.SideX+w <= winW {
			x = pl.SideX
		} else {
			x = max(0, pl.SideXL-w)
		}

		y = max(0, min(pl.SideY, winH-h))
	case pl.AtX != PlaceNone: // at a point (context menus)
		x = max(0, min(pl.AtX, winW-w))
		y = pl.AtY

		if y+h > winH {
			y = max(0, y-h)
		}

	default: // below the owner; flipped above when there is no room
		if o != nil {
			w = max(w, o.W)
		}

		var ox, oy, oh int

		if o != nil {
			ox, oy, oh = o.X, o.Y, o.H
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
