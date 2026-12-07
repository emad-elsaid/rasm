// The first widget classes: label, separator, box, and the draw tree.
// Faithful port of those classes in upstream kit/intern/kit_widgets.c
// and draw_tree_in from kit_core.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import "github.com/emad-elsaid/bui-go/gpu"

// labelMeasure is label_measure: the widest line of a multi-line label.
func labelMeasure(n *Node) (int, int) {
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
		if w := int(ContentWidth(part, n.Icon, n.Flags&NFBold != 0)); w > widest {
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
		h = maxi(Unit(), int(float32(lines)*LineHeight())+Pad())
	} else {
		h = Unit()
	}
	return w, h
}

// labelDraw is label_draw.
func labelDraw(n *Node) {
	c := ActiveTheme().Text
	if n.HasColorText {
		c = n.ColorText
	}
	if !n.Enabled() {
		c[3] /= 2
	}
	r := n.nodeRect()
	if n.Icon != 0 {
		TextIcon(r, n.Text, n.Icon, c, n.Align, n.Enabled())
	} else {
		// BUT_NO_TEXT_PADDING: labels without icons sit one pixel in
		TextInPad(r, n.Text, c, n.Align, n.Flags&NFBold != 0, int(Px()))
	}
}

var labelClass = &Class{Name: "label", Measure: labelMeasure, Draw: labelDraw}

// separatorInit is separator_init.
func separatorInit(n *Node) { n.Factor = 0.5 }

// separatorMeasure is separator_measure.
func separatorMeasure(n *Node) (int, int) {
	size := maxi(1, int(n.Factor*float64(Unit())))
	if n.Flags&NFVertical != 0 {
		return size, 0
	}
	return 0, size
}

// separatorDraw is separator_draw: only when NF_LINE, the theme's
// text color at 0.15 alpha (kit_widgets.c 1632-1644).
func separatorDraw(n *Node) {
	if n.Flags&NFLine == 0 {
		return
	}
	r := n.nodeRect()
	c := RGBAAlpha(ActiveTheme().Text, 0.15)
	if n.Flags&NFVertical != 0 {
		FillF(float32(r.Xmin)+float32(r.W()/2), float32(r.Ymin), 1, float32(r.H()), c)
	} else {
		FillF(float32(r.Xmin), float32(r.Ymin)+float32(r.H()/2), float32(r.W()), 1, c)
	}
}

var separatorClass = &Class{
	Name:    "separator",
	Init:    separatorInit,
	Measure: separatorMeasure,
	Draw:    separatorDraw,
}

// boxInit is box_init.
func boxInit(n *Node) { n.Padding = iround(0.3 * float32(Unit())) }

// boxDraw is box_draw: the theme's box color as a widget background
// (bk_widget_box over the ported widget base).
func boxDraw(n *Node) {
	r := n.nodeRect()
	w := ActiveTheme().Box
	rad := float32(Unit()) * w.Roundness
	corners := n.Corners &^ int(w.SquareCorners)
	emboss := RGBA(ActiveTheme().Emboss)
	if w.Outline[3] == 0 || w.NoEmboss != 0 {
		emboss = [4]float32{0, 0, 0, 0}
	}
	Active.R.WidgetBase(&gpu.WidgetBase{
		Rect:      [4]float32{float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H())},
		Rad:       rad,
		Radi:      rad - Px(), // round_box_edges: the inner is a pixel in
		Corners:   corners,
		Inner1:    RGBA(w.Inner),
		Inner2:    RGBA(w.Inner), // Shaded == 0 in both presets
		Outline:   RGBA(w.Outline),
		Emboss:    emboss,
		Pixelsize: Px(),
	})
}

var boxClass = &Class{
	Name:    "box",
	Init:    boxInit,
	Measure: columnMeasure,
	Arrange: columnArrange,
	Draw:    boxDraw,
}

func init() {
	RegisterClass(labelClass)
	RegisterClass(separatorClass)
	RegisterClass(boxClass)
}

// DrawTree is bk_draw_tree: the frame's draw pass over a node subtree.
func DrawTree(n *Node) {
	if !n.Visible() {
		return
	}
	if n.Geom != nil && n.Geom.HasClip {
		ClipPush(n.Geom.Clip[0], n.Geom.Clip[1], n.Geom.Clip[2], n.Geom.Clip[3])
		drawTreeIn(n)
		ClipPop()
		return
	}
	drawTreeIn(n)
}

func drawTreeIn(n *Node) {
	if n.Class.DrawTree != nil {
		n.Class.DrawTree(n)
		return
	}
	// skip whole subtrees outside the redrawn region: all the node and
	// its kids draw lies within its reach
	m := maxi(classMargin(n), n.Reach)
	r := R(n.X-m, n.Y-m, n.W+2*m, n.H+2*m)
	if !ClipVisible(r) {
		return
	}
	if n.Class.Draw != nil {
		withTextScale(n, func() { n.Class.Draw(n) })
	}
	for _, k := range n.Kids {
		DrawTree(k)
	}
}
