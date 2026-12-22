// SPDX-License-Identifier: GPL-3.0-or-later

package zoomview

import (
	"math"
	"slices"

	"github.com/emad-elsaid/rasm"
)

type tool int

const (
	idle tool = iota
	pan
	measure
	box
	lasso
	vertical
	horizontal
)

// Selection is an implicitly closed box or freehand polygon in content coordinates.
type Selection []Point

// Contains tests a point against the polygon using the even-odd rule.
func (s Selection) Contains(p Point) bool {
	if len(s) < 3 {
		return false
	}

	inside := false
	a := s[len(s)-1]

	for _, b := range s {
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < a.X+(p.Y-a.Y)*(b.X-a.X)/(b.Y-a.Y) {
			inside = !inside
		}

		a = b
	}

	return inside
}

// Selection returns an independent copy of the last committed polygon.
func (v *ZoomView) Selection() Selection {
	return slices.Clone(v.selected)
}

// Clear removes annotations and guides without moving the camera.
func (v *ZoomView) Clear() {
	v.Cancel()

	v.selected = nil
	v.measurement = nil
	v.opt.GuidesX = nil
	v.opt.GuidesY = nil
	v.Invalidate()
}

// Press starts a pan, modified selection, measurement or ruler guide.
func (v *ZoomView) Press(e *rasm.InputEvent) int {
	v.before = v.offset
	v.start = v.World(e.X, e.Y)

	r := v.content()

	switch {
	case e.Button == 2 && e.Mods&(rasm.Shift|rasm.Ctrl|rasm.Alt) == 0:
		v.mode = pan
	case e.X < r.Xmin && e.Y < r.Ymin:
		v.Clear()

		return 1
	case e.X < r.Xmin:
		v.mode = vertical
	case e.Y < r.Ymin:
		v.mode = horizontal
	case rasm.EvAlt(e):
		v.mode = measure
	case rasm.EvCtrl(e):
		v.mode = lasso
	case rasm.EvShift(e):
		v.mode = box
	default:
		v.mode = pan
	}

	if v.mode == measure || v.mode == box {
		v.start = v.snap(v.start)
	}

	v.end = v.start

	return v.Drag(e)
}

// Drag previews the active tool, keeping captured annotations inside the viewport.
func (v *ZoomView) Drag(e *rasm.InputEvent) int {
	if v.mode == idle {
		return 0
	}

	if v.mode == pan {
		v.SetView(v.before.X+float64(e.Dx), v.before.Y+float64(e.Dy), v.zoom)

		return 1
	}

	r := v.content()

	v.end = v.World(rasm.ClampI(e.X, r.Xmin, r.Xmax-1), rasm.ClampI(e.Y, r.Ymin, r.Ymax-1))

	switch v.mode {
	case idle, pan, vertical, horizontal:
	case measure, box:
		v.end = v.snap(v.end)
	case lasso:
		if len(v.path) == 0 || v.path[len(v.path)-1] != v.end {
			v.path = append(v.path, v.end)
		}
	}

	v.Invalidate()

	return 1
}

// Release commits one gesture before notifying the application.
func (v *ZoomView) Release(e *rasm.InputEvent) int {
	if v.Drag(e) == 0 {
		return 0
	}

	mode := v.mode

	v.mode = idle

	a, b := v.start, v.end

	switch mode {
	case idle, pan:
	case measure:
		v.measurement = Selection{a, b}
		if f := v.opt.OnMeasure; f != nil {
			f(a, b, math.Hypot(b.X-a.X, b.Y-a.Y))
		}
	case box, lasso:
		v.selected, v.path = v.path, nil
		if mode == box {
			v.selected = rectangle(a, b)
		}

		if len(v.selected) < 3 || (mode == box && (a.X == b.X || a.Y == b.Y)) {
			v.selected = nil
		}

		if f := v.opt.OnSelect; f != nil {
			f(v.Selection())
		}
	case vertical, horizontal:
		if v.content().Inside(e.X, e.Y) {
			if mode == vertical {
				v.opt.GuidesX = append(v.opt.GuidesX, b.X)
			} else {
				v.opt.GuidesY = append(v.opt.GuidesY, b.Y)
			}
		}
	}

	return 1
}

// Cancel discards a preview and restores the origin after an interrupted pan.
func (v *ZoomView) Cancel() {
	if v.mode == pan {
		v.SetView(v.before.X, v.before.Y, v.zoom)
	}

	v.mode = idle
	v.path = nil
	v.Invalidate()
}

func (v *ZoomView) snap(p Point) Point {
	return Point{nearest(p.X, v.opt.GuidesX, 6/v.zoom), nearest(p.Y, v.opt.GuidesY, 6/v.zoom)}
}

func nearest(x float64, guides []float64, tolerance float64) float64 {
	best := x

	for _, g := range guides {
		if d := math.Abs(g - x); d <= tolerance {
			best, tolerance = g, d
		}
	}

	return best
}

func rectangle(a, b Point) Selection {
	return Selection{a, {b.X, a.Y}, b, {a.X, b.Y}}
}
