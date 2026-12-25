// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// DrawTree draws the widget and its descendants for the current frame.
func DrawTree(widget Widget, rd *Renderer) {
	drawTreeWith(BaseOf(widget), rd, nil)
}

func drawTreeWith(n *Base, rd *Renderer, drawer Drawer) {
	if !n.Visible() {
		return
	}

	if n.Geom != nil && n.Geom.HasClip {
		c := n.Geom.Clip
		rd.ClipPush(c.Min.X, c.Min.Y, c.Dx(), c.Dy())
		drawTreeIn(n, rd, drawer)
		rd.ClipPop()

		return
	}

	drawTreeIn(n, rd, drawer)
}

func drawLift(rd *Renderer) *Base {
	if rd.Ctx == nil {
		return nil
	}

	return rd.Ctx.Overlay.Node
}

// DrawKids is DrawTree over every child; a lifted node draws last.
func DrawKids(widget Widget, rd *Renderer) {
	n := BaseOf(widget)
	DrawFilteredKids(n, rd, nil)
}

// DrawFilteredKids draws matching children, deferring any lifted node.
func DrawFilteredKids(n *Base, rd *Renderer, shown func(*Base) bool) {
	lift := drawLift(rd)

	var deferred *Base

	for _, k := range n.Kids {
		if shown != nil && !shown(k) {
			continue
		}

		if lift != nil && lift.IsWithin(k) {
			deferred = k

			continue
		}

		DrawTree(k, rd)
	}

	if deferred != nil {
		DrawTree(deferred, rd)
	}
}

func drawTreeIn(n *Base, rd *Renderer, drawer Drawer) {
	c, tree := n.Widget.(TreeDrawer)
	if !tree && !drawLift(rd).IsWithin(n) {
		margin := max(classMargin(n), n.Reach)
		rect := Pixels(n.X-margin, n.Y-margin, n.W+2*margin, n.H+2*margin)

		if !rd.ClipVisible(rect) {
			return
		}
	}

	parent := rd.painting
	scale := rd.TextScale

	rd.painting = n
	rd.TextScale = 1

	if n.FontScale > 0 {
		rd.TextScale = n.FontScale
	}

	defer func() {
		rd.TextScale = scale
		rd.painting = parent

		if n.visuals != nil {
			full := NodeRect(n).In(rd.Clip)
			n.visuals.finish(full || rd.Ctx != nil && rd.Ctx.FullDirty)
		}
	}()

	if tree {
		rd.traceDraw(n)
		c.DrawTree(rd)

		return
	}

	if drawer == nil {
		drawer, _ = n.Widget.(Drawer)
	}

	if drawer != nil {
		rd.traceDraw(n)
		drawer.Draw(rd)
	}

	DrawKids(n, rd)
}
