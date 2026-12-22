// SPDX-License-Identifier: GPL-3.0-or-later

package icons

import "github.com/emad-elsaid/rasm/gpu"

const (
	line = iota
	triangle
	ring
	frame
)

type op struct {
	kind uint8
	args [6]float32
}

// DrawVector draws primitive artwork in a square at (x, y) and ignores SVGs.
func (icon Icon) DrawVector(r *gpu.Raster, x, y, size float32, c [4]float32) {
	if icon.IsZero() {
		return
	}

	lw := max(1, size*0.085)
	px := func(v float32) float32 { return x + v*size }
	py := func(v float32) float32 { return y + v*size }

	for _, op := range icon.ops {
		a := op.args
		switch op.kind {
		case line:
			r.Line(px(a[0]), py(a[1]), px(a[2]), py(a[3]), lw*a[4], c)
		case triangle:
			r.Polygon([][2]float32{{px(a[0]), py(a[1])}, {px(a[2]), py(a[3])}, {px(a[4]), py(a[5])}}, c)
		case ring:
			r.Ellipse(px(a[0]), py(a[1]), a[2]*size, a[3]*size, lw*a[4], c)
		case frame:
			r.Widget(px(a[0]), py(a[1]), a[2]*size, a[3]*size, a[4]*size, gpu.CornerAll, nil, nil, &c, lw*a[5], nil)
		}
	}
}

func historyArrow(redo bool) []op {
	x := func(v float64) float32 {
		if redo {
			return float32(1 - v)
		}

		return float32(v)
	}
	points := [...][2]float32{
		{x(.2975), .4},
		{x(.3547), .3301},
		{x(.4312), .282},
		{x(.5191), .2608},
		{x(.6091), .2687},
		{x(.6919), .3048},
		{x(.7589), .3654},
		{x(.8031), .4442},
		{x(.8199), .533},
		{x(.8076), .6225},
		{x(.7673), .7034},
		{x(.7034), .7673},
		{x(.6225), .8076},
		{x(.533), .8199},
		{x(.4442), .8031},
	}

	ops := make([]op, 0, len(points))
	for i, p := range points[1:] {
		prev := points[i]

		ops = append(ops, op{line, [6]float32{prev[0], prev[1], p[0], p[1], 1.1}})
	}

	return append(ops, op{triangle, [6]float32{x(.12), .3, x(.36), .24, x(.26), .48}})
}

// shared: these six immutable drawings have no SVG counterpart.
var (
	artCollection = artwork{name: "COLLECTION", ops: []op{
		{frame, [6]float32{0.16, 0.24, 0.68, 0.56, 0.1, 1.0}},
		{line, [6]float32{0.16, 0.42, 0.84, 0.42, 1.0, 0.0}},
	}}
	artMinus = artwork{name: "MINUS", ops: []op{
		{line, [6]float32{0.18, 0.5, 0.82, 0.5, 1.2, 0.0}},
	}}
	artNew = artwork{name: "NEW", ops: []op{
		{line, [6]float32{0.24, 0.1, 0.6, 0.1, 1.0, 0.0}},
		{line, [6]float32{0.6, 0.1, 0.78, 0.28, 1.0, 0.0}},
		{line, [6]float32{0.78, 0.28, 0.78, 0.9, 1.0, 0.0}},
		{line, [6]float32{0.78, 0.9, 0.24, 0.9, 1.0, 0.0}},
		{line, [6]float32{0.24, 0.9, 0.24, 0.1, 1.0, 0.0}},
		{line, [6]float32{0.6, 0.1, 0.6, 0.28, 1.0, 0.0}},
		{line, [6]float32{0.6, 0.28, 0.78, 0.28, 1.0, 0.0}},
	}}
	artRedo   = artwork{name: "REDO", ops: historyArrow(true)}
	artSearch = artwork{name: "SEARCH", ops: []op{
		{ring, [6]float32{0.43, 0.43, 0.24, 0.24, 1.0, 0.0}},
		{line, [6]float32{0.6, 0.6, 0.84, 0.84, 1.5, 0.0}},
	}}
	artUndo = artwork{name: "UNDO", ops: historyArrow(false)}
)

// Collection returns the collection vector icon.
func Collection() Icon {
	return Icon{&artCollection}
}

// Minus returns the minus vector icon.
func Minus() Icon {
	return Icon{&artMinus}
}

// New returns the new vector icon.
func New() Icon {
	return Icon{&artNew}
}

// Redo returns the redo vector icon.
func Redo() Icon {
	return Icon{&artRedo}
}

// Search returns the search vector icon.
func Search() Icon {
	return Icon{&artSearch}
}

// Undo returns the undo vector icon.
func Undo() Icon {
	return Icon{&artUndo}
}
