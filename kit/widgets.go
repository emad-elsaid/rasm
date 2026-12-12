// The first widget classes: label, separator, box, and the draw tree.
// Faithful port of those classes in upstream kit/intern/kit_widgets.c
// and draw_tree_in from kit_core.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// labelMeasure is label_measure: the widest line of a multi-line label.
func (rd *Renderer) labelMeasure(n *Node) (int, int) {
	if iw, ih, ok := NodeImageSize(n); ok && n.Text == "" {
		return iw, ih
	}
	s := n.Text
	widest := 0
	lines := 1
	for line := s; ; lines++ {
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
		if w := int(rd.ContentWidth(part, n.Icon, n.Flags&NFBold != 0)); w > widest {
			widest = w
		}
		if end < 0 {
			break
		}
		line = line[end+1:]
	}
	w := widest + 2*Pad()
	var h int
	if lines > 1 {
		h = max(Unit(), int(float32(lines)*rd.LineHeight())+Pad())
	} else {
		h = Unit()
	}
	return w, h
}

// labelDraw is label_draw.
func (rd *Renderer) labelDraw(n *Node) {
	c := ActiveTheme().Text
	if n.HasColorText {
		c = n.ColorText
	}
	if !n.Enabled() {
		c[3] /= 2
	}
	r := NodeRect(n)
	if nodeImageRef(n) != nil {
		rd.nodeImageDraw(n, r, AlphaOr(n, 1, 0.5))
		if n.Text == "" {
			return
		}
	}
	if n.Icon != 0 {
		rd.TextIcon(r, n.Text, n.Icon, c, n.Align, n.Enabled())
	} else {
		// BUT_NO_TEXT_PADDING: labels without icons sit one pixel in
		rd.TextInPad(r, n.Text, c, n.Align, n.Flags&NFBold != 0, int(Px()))
	}
}

// labelBehaviour is the label class.
type labelBehaviour struct{}

func (labelBehaviour) ClassName() string { return "label" }
func (labelBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.labelMeasure(n)
}
func (labelBehaviour) Draw(rd *Renderer, n *Node) { rd.labelDraw(n) }

var labelClass = NewClass(labelBehaviour{}, ClassMeta{Name: "label", A11yRole: RoleLabel})

// separatorInit is separator_init.
func separatorInit(n *Node) { n.Factor = 0.5 }

// separatorMeasure is separator_measure.
func (rd *Renderer) separatorMeasure(n *Node) (int, int) {
	size := max(1, int(n.Factor*float64(Unit())))
	if n.Flags&NFVertical != 0 {
		return size, 0
	}
	return 0, size
}

// separatorDraw is separator_draw: only when NF_LINE, the theme's
// text color at 0.15 alpha (kit_widgets.c 1632-1644).
func (rd *Renderer) separatorDraw(n *Node) {
	if n.Flags&NFLine == 0 {
		return
	}
	r := NodeRect(n)
	c := RGBAAlpha(ActiveTheme().Text, 0.15)
	if n.Flags&NFVertical != 0 {
		rd.FillF(float32(r.Xmin)+float32(r.W()/2), float32(r.Ymin), 1, float32(r.H()), c)
	} else {
		rd.FillF(float32(r.Xmin), float32(r.Ymin)+float32(r.H()/2), float32(r.W()), 1, c)
	}
}

// separatorBehaviour is the separator class.
type separatorBehaviour struct{}

func (separatorBehaviour) ClassName() string { return "separator" }
func (separatorBehaviour) Init(n *Node)      { separatorInit(n) }
func (separatorBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.separatorMeasure(n)
}
func (separatorBehaviour) Draw(rd *Renderer, n *Node) { rd.separatorDraw(n) }

var separatorClass = NewClass(separatorBehaviour{}, ClassMeta{Name: "separator"})

// boxInit is box_init.
func boxInit(n *Node) { n.Padding = IRound(0.3 * float32(Unit())) }

// boxDraw is box_draw: bk_widget_box, which clamps the corners and applies
// the theme's BorderExtra and emboss options.
func (rd *Renderer) boxDraw(n *Node) {
	w := ActiveTheme().Box
	rd.WidgetBox(&w, NodeRect(n), n.Corners, nil)
}

// boxBehaviour is the box class: a column that draws a frame.
type boxBehaviour struct{}

func (boxBehaviour) ClassName() string { return "box" }
func (boxBehaviour) Init(n *Node)      { boxInit(n) }
func (boxBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.columnMeasure(n)
}
func (boxBehaviour) Arrange(rd *Renderer, n *Node) { rd.columnArrange(n) }
func (boxBehaviour) Draw(rd *Renderer, n *Node)    { rd.boxDraw(n) }

var boxClass = NewClass(boxBehaviour{}, ClassMeta{Name: "box"})

func init() {
	RegisterClass(labelClass)
	RegisterClass(separatorClass)
	RegisterClass(boxClass)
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

// drawLift is the node a drag draws outside its layout place, if any.
func drawLift(rd *Renderer) *Node {
	if rd.Ctx == nil {
		return nil
	}
	return rd.Ctx.DragLift
}

// DrawKids is DrawTree over every child; a lifted node draws last so a
// dragged panel floats above its siblings.
func DrawKids(n *Node, rd *Renderer) { drawKids(n, rd, nil) }

// drawKids draws the children shown accepts, deferring the one a drag
// lifts so it stays above the siblings it passes.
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
	if n.Class.CanDrawTree() {
		n.Class.DrawTree(rd, n)
		return
	}
	// a lifted node draws outside its layout reach: draw the ancestors
	lift := drawLift(rd)
	if lift == nil || !lift.IsWithin(n) {
		// skip whole subtrees outside the redrawn region: all the node and
		// its kids draw lies within its reach
		m := max(classMargin(n), n.Reach)
		r := R(n.X-m, n.Y-m, n.W+2*m, n.H+2*m)
		if !rd.ClipVisible(r) {
			return
		}
	}
	if n.Class.CanDraw() {
		ts := rd.TextScale
		rd.TextScale = 1
		if n.FontScale > 0 {
			rd.TextScale = n.FontScale
		}
		n.Class.Draw(rd, n)
		rd.TextScale = ts
	}
	DrawKids(n, rd)
}
