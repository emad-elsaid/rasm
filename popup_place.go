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
	p := BaseOf(widget)
	ctx := p.Ctx()
	rd := CtxRenderer(ctx)

	if ctx != nil {
		if b := ctx.Layers.Bounds(p); b != (Rect{}) {
			Arrange(p, b.Xmin, b.Ymin, b.W(), b.H(), rd)

			return
		}
	}

	popupPlaceAuto(p, width, height, rd)
}

func popupPlaceAuto(p *Base, width, height int, rd *Renderer) {
	winW, winH := float32(width), float32(height)

	if IsFullWindowPopup(p) {
		Arrange(p, 0, 0, winW, winH, rd)

		return
	}

	pl := PopupPlaceOf(p)
	if pl == nil {
		return
	}

	w := NaturalW(p, rd)
	o := p.parent

	if pl.SideX == PlaceNone && pl.AtX == PlaceNone && o != nil {
		w = max(w, float32(o.W))
	}

	if pl.FitWindow {
		w = min(w, max(0, winW))
	}

	_, h := NaturalAtWidth(p, rd, w)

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
		x = max(0, min(float32(o.X), winW-w))
		y = float32(o.Y) + float32(o.H)

		if y+h > winH && float32(o.Y) >= h {
			y = float32(o.Y) - h
		}
	}

	if pl.FitWindow {
		h = min(h, max(0, winH))
		x, y = max(0, min(x, winW-w)), max(0, min(y, winH-h))
	}

	Arrange(p, x, y, w, h, rd)
}
