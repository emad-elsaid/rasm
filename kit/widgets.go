// The first widgets: label, separator, box, and the draw tree.
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// Label displays text, an icon, or an image.
type Label struct {
	Base
	ImageData
	Caption
	LeadingIcon
	TextTint
	Align int
	Bold  bool
}

// WidgetInfo returns the label widget's class metadata.
func (*Label) WidgetInfo() Metadata {
	return Metadata{Name: "label", A11yRole: RoleLabel}
}

// Measure sizes the label to its image or widest line of text.
func (w *Label) Measure(rd *Renderer) (int, int) {
	if iw, ih, ok := w.ImageSize(); ok && w.Text == "" {
		return iw, ih
	}

	widest, lines := 0, 1
	for line := w.Text; ; lines++ {
		end := -1

		for i := range len(line) {
			if line[i] == '\n' {
				end = i
				break
			}
		}
		part := line
		if end >= 0 {
			part = line[:end]
		}
		if width := int(rd.ContentWidth(part, w.Icon, w.Bold)); width > widest {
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

// Draw paints the content at reduced opacity when disabled.
func (w *Label) Draw(rd *Renderer) {
	n := w.BaseWidget()
	color := rd.ThemeSnapshot().Text
	if w.HasColorText {
		color = w.ColorText
	}
	if !n.Enabled() {
		color[3] /= 2
	}
	rect := NodeRect(n)
	if nodeImageRef(n) != nil {
		rd.nodeImageDraw(n, rect, AlphaOr(n, 1, 0.5))
		if w.Text == "" {
			return
		}
	}
	if w.Icon != 0 {
		rd.TextIcon(rect, w.Text, w.Icon, color, w.Align, n.Enabled())
	} else {
		rd.TextInPad(rect, w.Text, color, w.Align, w.Bold, int(rd.Px()))
	}
}

// Separator reserves space with an optional dividing line.
type Separator struct {
	Vertical, Line bool
	Base

	FactorValue
}

// WidgetInfo returns the separator widget's class metadata.
func (*Separator) WidgetInfo() Metadata {
	return Metadata{Name: "separator"}
}

// Measure reserves thickness perpendicular to the divider.
func (w *Separator) Measure(rd *Renderer) (int, int) {
	size := max(1, int(w.Factor*float64(rd.Unit())))
	if w.Vertical {
		return size, 0
	}

	return 0, size
}

// Draw paints a centered line when Line is enabled.
func (w *Separator) Draw(rd *Renderer) {
	n := w.BaseWidget()
	if !w.Line {
		return
	}
	rect := NodeRect(n)
	color := RGBAAlpha(rd.ThemeSnapshot().Text, 0.15)
	if w.Vertical {
		rd.FillF(float32(rect.Xmin)+float32(rect.W()/2), float32(rect.Ymin), 1, float32(rect.H()), color)
	} else {
		rd.FillF(float32(rect.Xmin), float32(rect.Ymin)+float32(rect.H()/2), float32(rect.W()), 1, color)
	}
}

// Box groups a column of children on a themed background.
type Box struct {
	Base
	StackLayout
}

// WidgetInfo returns the box widget's class metadata.
func (*Box) WidgetInfo() Metadata {
	return Metadata{Name: "box"}
}

// Measure computes the natural size of the enclosed column.
func (w *Box) Measure(rd *Renderer) (int, int) {
	return rd.columnMeasure(w)
}

// Arrange stacks children within the box padding.
func (w *Box) Arrange(rd *Renderer) {
	rd.columnArrange(w)
}

// Draw paints the themed background with the configured corners.
func (w *Box) Draw(rd *Renderer) {
	n := w.BaseWidget()
	box := rd.ThemeSnapshot().Box
	rd.WidgetBox(&box, NodeRect(n), n.Corners, nil)
}

// DrawTree is bk_draw_tree: the frame's draw pass over a node subtree.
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

	return rd.Ctx.DragLift
}

// DrawKids is DrawTree over every child; a lifted node draws last.
func DrawKids(widget Widget, rd *Renderer) {
	n := BaseOf(widget)
	drawFilteredKids(n, rd, nil)
}

func drawFilteredKids(n *Base, rd *Renderer, shown func(*Base) bool) {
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
