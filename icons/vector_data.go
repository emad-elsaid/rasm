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
	artRedo = artwork{name: "REDO", ops: []op{
		{line, [6]float32{0.7025, 0.4, 0.6453, 0.3301, 1.1, 0.0}},
		{line, [6]float32{0.6453, 0.3301, 0.5688, 0.282, 1.1, 0.0}},
		{line, [6]float32{0.5688, 0.282, 0.4809, 0.2608, 1.1, 0.0}},
		{line, [6]float32{0.4809, 0.2608, 0.3909, 0.2687, 1.1, 0.0}},
		{line, [6]float32{0.3909, 0.2687, 0.3081, 0.3048, 1.1, 0.0}},
		{line, [6]float32{0.3081, 0.3048, 0.2411, 0.3654, 1.1, 0.0}},
		{line, [6]float32{0.2411, 0.3654, 0.1969, 0.4442, 1.1, 0.0}},
		{line, [6]float32{0.1969, 0.4442, 0.1801, 0.533, 1.1, 0.0}},
		{line, [6]float32{0.1801, 0.533, 0.1924, 0.6225, 1.1, 0.0}},
		{line, [6]float32{0.1924, 0.6225, 0.2327, 0.7034, 1.1, 0.0}},
		{line, [6]float32{0.2327, 0.7034, 0.2966, 0.7673, 1.1, 0.0}},
		{line, [6]float32{0.2966, 0.7673, 0.3775, 0.8076, 1.1, 0.0}},
		{line, [6]float32{0.3775, 0.8076, 0.467, 0.8199, 1.1, 0.0}},
		{line, [6]float32{0.467, 0.8199, 0.5558, 0.8031, 1.1, 0.0}},
		{triangle, [6]float32{0.88, 0.3, 0.64, 0.24, 0.74, 0.48}},
	}}
	artSearch = artwork{name: "SEARCH", ops: []op{
		{ring, [6]float32{0.43, 0.43, 0.24, 0.24, 1.0, 0.0}},
		{line, [6]float32{0.6, 0.6, 0.84, 0.84, 1.5, 0.0}},
	}}
	artUndo = artwork{name: "UNDO", ops: []op{
		{line, [6]float32{0.2975, 0.4, 0.3547, 0.3301, 1.1, 0.0}},
		{line, [6]float32{0.3547, 0.3301, 0.4312, 0.282, 1.1, 0.0}},
		{line, [6]float32{0.4312, 0.282, 0.5191, 0.2608, 1.1, 0.0}},
		{line, [6]float32{0.5191, 0.2608, 0.6091, 0.2687, 1.1, 0.0}},
		{line, [6]float32{0.6091, 0.2687, 0.6919, 0.3048, 1.1, 0.0}},
		{line, [6]float32{0.6919, 0.3048, 0.7589, 0.3654, 1.1, 0.0}},
		{line, [6]float32{0.7589, 0.3654, 0.8031, 0.4442, 1.1, 0.0}},
		{line, [6]float32{0.8031, 0.4442, 0.8199, 0.533, 1.1, 0.0}},
		{line, [6]float32{0.8199, 0.533, 0.8076, 0.6225, 1.1, 0.0}},
		{line, [6]float32{0.8076, 0.6225, 0.7673, 0.7034, 1.1, 0.0}},
		{line, [6]float32{0.7673, 0.7034, 0.7034, 0.7673, 1.1, 0.0}},
		{line, [6]float32{0.7034, 0.7673, 0.6225, 0.8076, 1.1, 0.0}},
		{line, [6]float32{0.6225, 0.8076, 0.533, 0.8199, 1.1, 0.0}},
		{line, [6]float32{0.533, 0.8199, 0.4442, 0.8031, 1.1, 0.0}},
		{triangle, [6]float32{0.12, 0.3, 0.36, 0.24, 0.26, 0.48}},
	}}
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
