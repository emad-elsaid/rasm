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

func historyArrow(redo bool) [15]op {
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

	var ops [15]op

	for i, p := range points[1:] {
		prev := points[i]

		ops[i] = op{line, [6]float32{prev[0], prev[1], p[0], p[1], 1.1}}
	}

	ops[14] = op{triangle, [6]float32{x(.12), .3, x(.36), .24, x(.26), .48}}

	return ops
}

func drawVector(icon Icon, r *gpu.Raster, x, y, size float32, c [4]float32) {
	switch icon {
	case Collection():
		drawOps([]op{
			{frame, [6]float32{0.16, 0.24, 0.68, 0.56, 0.1, 1.0}},
			{line, [6]float32{0.16, 0.42, 0.84, 0.42, 1.0, 0.0}},
		}, r, x, y, size, c)
	case Minus():
		drawOps([]op{
			{line, [6]float32{0.18, 0.5, 0.82, 0.5, 1.2, 0.0}},
		}, r, x, y, size, c)
	case New():
		drawOps([]op{
			{line, [6]float32{0.24, 0.1, 0.6, 0.1, 1.0, 0.0}},
			{line, [6]float32{0.6, 0.1, 0.78, 0.28, 1.0, 0.0}},
			{line, [6]float32{0.78, 0.28, 0.78, 0.9, 1.0, 0.0}},
			{line, [6]float32{0.78, 0.9, 0.24, 0.9, 1.0, 0.0}},
			{line, [6]float32{0.24, 0.9, 0.24, 0.1, 1.0, 0.0}},
			{line, [6]float32{0.6, 0.1, 0.6, 0.28, 1.0, 0.0}},
			{line, [6]float32{0.6, 0.28, 0.78, 0.28, 1.0, 0.0}},
		}, r, x, y, size, c)
	case Redo(), Undo():
		ops := historyArrow(icon == Redo())
		drawOps(ops[:], r, x, y, size, c)
	case Search():
		drawOps([]op{
			{ring, [6]float32{0.43, 0.43, 0.24, 0.24, 1.0, 0.0}},
			{line, [6]float32{0.6, 0.6, 0.84, 0.84, 1.5, 0.0}},
		}, r, x, y, size, c)
	}
}

// Collection returns the collection vector icon.
func Collection() Icon {
	return Icon{name: "COLLECTION"}
}

// Minus returns the minus vector icon.
func Minus() Icon {
	return Icon{name: "MINUS"}
}

// New returns the new vector icon.
func New() Icon {
	return Icon{name: "NEW"}
}

// Redo returns the redo vector icon.
func Redo() Icon {
	return Icon{name: "REDO"}
}

// Search returns the search vector icon.
func Search() Icon {
	return Icon{name: "SEARCH"}
}

// Undo returns the undo vector icon.
func Undo() Icon {
	return Icon{name: "UNDO"}
}
