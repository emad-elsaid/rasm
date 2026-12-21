// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ShiftTree translates a subtree for painting; undo the shift before returning from DrawTree.
func (n *Base) ShiftTree(dx, dy int) {
	n.X += dx
	n.Y += dy

	if g := n.Geom; g != nil && g.HasClip {
		g.Clip[0] += dx
		g.Clip[1] += dy
	}

	for _, c := range n.Kids {
		c.ShiftTree(dx, dy)
	}
}

// DrawTree draws the widget and its descendants for the current frame.
func DrawTree(widget Widget, rd *Renderer) {
	n := BaseOf(widget)
	if !n.Visible() {
		return
	}

	if n.Geom != nil && n.Geom.HasClip {
		rd.ClipPush(n.Geom.Clip[0], n.Geom.Clip[1], n.Geom.Clip[2], n.Geom.Clip[3])
		drawTreeIn(n, rd)
		rd.ClipPop()

		return
	}

	drawTreeIn(n, rd)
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

func drawTreeIn(n *Base, rd *Renderer) {
	c, tree := n.Widget.(TreeDrawer)
	if !tree && !drawLift(rd).IsWithin(n) {
		margin := max(classMargin(n), n.Reach)
		rect := R(n.X-margin, n.Y-margin, n.W+2*margin, n.H+2*margin)

		if !rd.ClipVisible(rect) {
			return
		}
	}

	parent := rd.painting

	rd.painting = n

	defer func() {
		rd.painting = parent
		if n.visuals != nil {
			clip := rd.Clip
			full := clip[0] <= n.X && clip[1] <= n.Y && clip[2] >= n.X+n.W && clip[3] >= n.Y+n.H
			n.visuals.finish(full || rd.Ctx != nil && rd.Ctx.FullDirty)
		}
	}()

	if tree {
		rd.traceDraw(n)
		c.DrawTree(rd)

		return
	}

	if c, ok := n.Widget.(Drawer); ok {
		rd.traceDraw(n)

		scale := rd.TextScale

		rd.TextScale = 1

		if n.FontScale > 0 {
			rd.TextScale = n.FontScale
		}

		c.Draw(rd)

		rd.TextScale = scale
	}

	DrawKids(n, rd)
}

func (rd *Renderer) traceDraw(n *Base) {
	if rd.Ctx == nil {
		return
	}

	if tr := rd.Ctx.Trace; tr != nil && tr.Draw != nil {
		tr.Draw(n, rd.Clip)
	}
}
