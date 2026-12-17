// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// NewColumn stacks its children vertically.
func NewColumn(children ...Widget) *Column {
	return NewColumnWith(StackOpts{}, children...)
}

// NewColumnWith stacks children with options.
func NewColumnWith(o StackOpts, children ...Widget) *Column {
	return newStack(&Column{}, o, children)
}

// NewRow lays its children out horizontally; they share the width by
// Weight unless Fixed.
func NewRow(children ...Widget) *Row {
	return NewRowWith(StackOpts{}, children...)
}

// NewRowWith lays out children with options.
func NewRowWith(o StackOpts, children ...Widget) *Row {
	return newStack(&Row{}, o, children)
}

// SplitOpts is Split.
type SplitOpts struct {
	StackOpts
	Factor *float64 // nil uses 0.4, as Blender's layout.split
}

// NewSplitWith is a Row where left takes Factor of the width.
func NewSplitWith(left, right Widget, opts ...SplitOpts) *Split {
	o := OneOption(opts)
	f := 0.4
	if o.Factor != nil {
		f = *o.Factor
	}
	w := newStack(&Split{}, o.StackOpts, []Widget{left, right})
	w.setWeights(float32(f), BaseOf(left), BaseOf(right))

	return w
}

// NewBox is a padded column on the theme's box background.
func NewBox(children ...Widget) *Box {
	return NewBoxWith(StackOpts{}, children...)
}

// NewBoxWith creates a box with options.
func NewBoxWith(o StackOpts, children ...Widget) *Box {
	box := &Box{}
	box.Padding = IRound(0.3 * float32(Unit()))

	return newStack(box, o, children)
}

// GridOpts is Grid.
type GridOpts struct {
	StackOpts
	Columns *int // nil keeps the kit's two columns
}

// NewGrid flows its children through Columns equal-width columns.
func NewGrid(children ...Widget) *Grid {
	return NewGridWith(GridOpts{}, children...)
}

// NewGridWith creates a grid with options.
func NewGridWith(o GridOpts, children ...Widget) *Grid {
	n := newStack(&Grid{Columns: 2}, o.StackOpts, children)
	if o.Columns != nil {
		n.SetColumns(*o.Columns)
	}

	return n
}

// ScrollOpts is ScrollView.
type ScrollOpts struct {
	Opts
	Height int      // viewport height in px; 0 uses Rows
	Rows   *float64 // natural height in units; nil uses 8
}

// NewScrollView is a fixed-height viewport over a taller child.
func NewScrollView(child Widget, opts ...ScrollOpts) *Scroll {
	o := OneOption(opts)
	n := NewScroll()
	o.Apply(n)
	if o.Height > 0 {
		n.SetHeight(float32(o.Height) / float32(Unit()))
	} else {
		rows := 8.0
		if o.Rows != nil {
			rows = *o.Rows
		}
		n.SetRows(int(rows))
	}
	if child != nil {
		n.Add(child)
	}

	return n
}
