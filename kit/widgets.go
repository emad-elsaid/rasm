// The first widgets: label, separator, box, and the draw tree.
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

type Label struct{ Base }

func (*Label) WidgetInfo() Metadata {
	return Metadata{Name: "label", A11yRole: RoleLabel}
}

func (w *Label) Measure(rd *Renderer) (int, int) {
	n := w.BaseWidget()
	if iw, ih, ok := n.ImageSize(); ok && n.Text == "" {
		return iw, ih
	}

	widest, lines := 0, 1
	for line := n.Text; ; lines++ {
		end := -1

		for i := 0; i < len(line); i++ {
			if line[i] == '\n' {
				end = i
				break
			}
		}
		part := line
		if end >= 0 {
			part = line[:end]
		}
		if width := int(rd.ContentWidth(part, n.Icon, n.Flags&NFBold != 0)); width > widest {
			widest = width
		}
		if end < 0 {
			break
		}
		line = line[end+1:]
	}
	height := rd.Unit()
	if lines > 1 {
		height = max(rd.Unit(), int(float32(lines)*rd.LineHeight())+rd.Pad())
	}
	return widest + 2*rd.Pad(), height
}

func (w *Label) Draw(rd *Renderer) {
	n := w.BaseWidget()
	color := rd.ThemeSnapshot().Text
	if n.HasColorText {
		color = n.ColorText
	}
	if !n.Enabled() {
		color[3] /= 2
	}
	rect := NodeRect(n)
	if nodeImageRef(n) != nil {
		rd.nodeImageDraw(n, rect, AlphaOr(n, 1, 0.5))
		if n.Text == "" {
			return
		}
	}
	if n.Icon != 0 {
		rd.TextIcon(rect, n.Text, n.Icon, color, n.Align, n.Enabled())
	} else {
		rd.TextInPad(rect, n.Text, color, n.Align, n.Flags&NFBold != 0, int(rd.Px()))
	}
}

type Separator struct{ Base }

func (*Separator) WidgetInfo() Metadata {
	return Metadata{Name: "separator"}
}

func (w *Separator) Measure(rd *Renderer) (int, int) {
	n := w.BaseWidget()
	size := max(1, int(n.Factor*float64(rd.Unit())))
	if n.Flags&NFVertical != 0 {
		return size, 0
	}
	return 0, size
}

func (w *Separator) Draw(rd *Renderer) {
	n := w.BaseWidget()
	if n.Flags&NFLine == 0 {
		return
	}
	rect := NodeRect(n)
	color := RGBAAlpha(rd.ThemeSnapshot().Text, 0.15)
	if n.Flags&NFVertical != 0 {
		rd.FillF(float32(rect.Xmin)+float32(rect.W()/2), float32(rect.Ymin), 1, float32(rect.H()), color)
	} else {
		rd.FillF(float32(rect.Xmin), float32(rect.Ymin)+float32(rect.H()/2), float32(rect.W()), 1, color)
	}
}

type Box struct{ Base }

func (*Box) WidgetInfo() Metadata {
	return Metadata{Name: "box"}
}

func (w *Box) Measure(rd *Renderer) (int, int) {
	return rd.columnMeasure(w.BaseWidget())
}

func (w *Box) Arrange(rd *Renderer) {
	rd.columnArrange(w.BaseWidget())
}

func (w *Box) Draw(rd *Renderer) {
	n := w.BaseWidget()
	box := rd.ThemeSnapshot().Box
	rd.WidgetBox(&box, NodeRect(n), n.Corners, nil)
}

// DrawTree is bk_draw_tree: the frame's draw pass over a node subtree.
func DrawTree(n *Node, rd *Renderer) {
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

func drawLift(rd *Renderer) *Node {
	if rd.Ctx == nil {
		return nil
	}
	return rd.Ctx.DragLift
}

// DrawKids is DrawTree over every child; a lifted node draws last.
func DrawKids(n *Node, rd *Renderer) {
	drawKids(n, rd, nil)
}

func drawKids(n *Node, rd *Renderer, shown func(*Node) bool) {
	lift := drawLift(rd)
	var deferred *Node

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

func drawTreeIn(n *Node, rd *Renderer) {
	if c, ok := n.Widget.(TreeDrawer); ok {
		c.DrawTree(rd)
		return
	}
	lift := drawLift(rd)
	if lift == nil || !lift.IsWithin(n) {
		margin := max(classMargin(n), n.Reach)
		rect := R(n.X-margin, n.Y-margin, n.W+2*margin, n.H+2*margin)
		if !rd.ClipVisible(rect) {
			return
		}
	}
	if c, ok := n.Widget.(Drawer); ok {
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
