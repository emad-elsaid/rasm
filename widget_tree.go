// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// DrawTree draws the widget and its descendants for the current frame.
func DrawTree(widget Widget, rd *Renderer) {
	drawNode(BaseOf(widget), rd, nil)
}

// DrawFragment paints in the caller's coordinates and scale with the widget's clip and trace.
func DrawFragment(widget Widget, rd *Renderer, paint func()) {
	drawNode(BaseOf(widget), rd, paint)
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

	for _, k := range n.ChildBases() {
		if rd.Ctx != nil && rd.Ctx.closed {
			return
		}

		if shown != nil && !shown(k) {
			continue
		}

		if lift != nil && lift.IsWithin(k) {
			deferred = k

			continue
		}

		drawNode(k, rd, nil)
	}

	if deferred != nil {
		drawNode(deferred, rd, nil)
	}
}

func drawNode(n *Base, rd *Renderer, paint func()) {
	if rd.Ctx != nil && rd.Ctx.closed || !n.Visible() || n.current == nil {
		return
	}

	if rd.painting != nil && rd.painting != n.parent && n.parent != nil && n.parent.borrowedBody() == n {
		return
	}

	if n.Geom != nil && n.Geom.HasClip {
		c := n.Geom.Clip.Add(rd.offset)
		rd.ClipPush(c.Min.X, c.Min.Y, c.Dx(), c.Dy())
		drawTreeIn(n, rd, paint)
		rd.ClipPop()

		return
	}

	drawTreeIn(n, rd, paint)
}

func drawLift(rd *Renderer) *Base {
	if rd.Ctx == nil {
		return nil
	}

	return rd.Ctx.overlay.Node
}

func drawTreeIn(n *Base, rd *Renderer, paint func()) {
	g := n.current
	c, tree := n.widget.(TreeDrawer)
	bounded := !tree || g.damageReady && n.Meta.Flags&ClsBoundedTree != 0

	if paint == nil && bounded && !drawLift(rd).IsWithin(n) {
		margin := max(classMargin(n), g.Reach)
		rect := Pixels(g.X+rd.offset.X-margin, g.Y+rd.offset.Y-margin, g.W+2*margin, g.H+2*margin)

		if !rd.ClipVisible(rect) {
			return
		}
	}

	previous, offset := rd.Bounds, rd.offset
	if paint == nil {
		rd.Bounds = g.Bounds
		if rd.offset.X != 0 || rd.offset.Y != 0 {
			rd.Bounds = rd.Bounds.translated(rd.offset.X, rd.offset.Y)
		}
	}

	parent, scale := rd.painting, rd.TextScale
	foreground, background := rd.Foreground, rd.Background

	rd.painting = n
	if paint == nil && (n.FontScale > 0 || parent != n.parent) {
		rd.TextScale = n.fontScale(rd)
	}

	defer func() {
		rd.Foreground, rd.Background = foreground, background
		rd.painting, rd.TextScale = parent, scale
		rd.Bounds, rd.offset = previous, offset

		if n.visuals != nil && (rd.Ctx == nil || !rd.Ctx.closed) {
			full := NodeRect(n).In(rd.Clip)
			n.visuals.finish(full || rd.full)
		}
	}()

	if paint != nil {
		rd.traceDraw(n)
		paint()

		return
	}

	if tree {
		rd.traceDraw(n)
		c.DrawTree(rd)

		return
	}

	if drawer, ok := n.widget.(Drawer); ok {
		rd.traceDraw(n)
		drawer.Draw(rd)
	}

	DrawKids(n, rd)
}
