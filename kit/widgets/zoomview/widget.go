// SPDX-License-Identifier: GPL-3.0-or-later

// Package zoomview provides a zoomable workspace for a widget subtree.
package zoomview

import (
	"math"
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
)

// Point is a position in unzoomed content pixels.
type Point struct {
	X, Y float64
}

// ZoomView clips a child and keeps annotations in its local coordinate system.
type ZoomView struct {
	kit.Base
	opt                Opt
	zoom               float64
	offset             Point
	left, top          int
	mode               tool
	start, end, before Point
	path               Selection
	selected           Selection
	measurement        Selection
}

// New places the child's natural bounds at the origin, initially at 1:1 unless Zoom is positive.
func New(child kit.Widget, o Opt) *ZoomView {
	o.GuidesX = slices.Clone(o.GuidesX)
	o.GuidesY = slices.Clone(o.GuidesY)
	v := &ZoomView{opt: o, zoom: 1}
	kit.InitBase(v)
	o.Apply(v)
	if o.Zoom > 0 {
		v.zoom = min(16, max(0.1, o.Zoom))
	}
	if child != nil {
		v.Add(child)
	}

	return v
}

// WidgetInfo enables middle-button navigation over interactive descendants.
func (*ZoomView) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "zoomview",
		A11yRole: kit.RoleGroup,
		Flags:    kit.ClsInteractive | kit.ClsButtons | kit.ClsDrags,
		Caps:     kit.CapPreciseWheel,
	}
}

// Measure reserves a viewport independent of the content extent.
func (*ZoomView) Measure(rd *kit.Renderer) (int, int) {
	return 16 * rd.Unit(), 10 * rd.Unit()
}

// Arrange scales both child bounds and renderer-local widget metrics.
func (v *ZoomView) Arrange(rd *kit.Renderer) {
	v.left, v.top = 0, 0
	if v.opt.Rulers {
		v.left, v.top = min(v.W, 2*rd.Unit()), min(v.H, rd.Unit())
	}
	if len(v.Kids) == 0 {
		return
	}
	child := v.Kids[0]
	w, h := kit.Natural(child, rd)
	x, y := v.Window(Point{})
	right, bottom := v.Window(Point{float64(w), float64(h)})

	prev := rd.ViewScale
	rd.ViewScale = rd.Scale() * float32(v.zoom)
	kit.Arrange(child, x, y, max(1, right-x), max(1, bottom-y), rd)
	rd.ViewScale = prev
}

// Hit reserves ruler strips for guide creation and lets interactive children take ordinary clicks.
func (v *ZoomView) Hit(x, y int) *kit.Base {
	if !v.Contains(x, y) {
		return nil
	}
	if v.content().Inside(x, y) && len(v.Kids) > 0 {
		if hit := kit.Hit(v.Kids[0], x, y); hit != nil {
			return hit
		}
	}

	return &v.Base
}

// Zoom returns the current magnification.
func (v *ZoomView) Zoom() float64 {
	return v.zoom
}

// World maps window pixels to unzoomed content coordinates.
func (v *ZoomView) World(x, y int) Point {
	return Point{(float64(x-v.X-v.left) - v.offset.X) / v.zoom, (float64(y-v.Y-v.top) - v.offset.Y) / v.zoom}
}

// Window rounds a content position to the nearest window pixel.
func (v *ZoomView) Window(p Point) (int, int) {
	return v.X + v.left + int(math.Round(v.offset.X+p.X*v.zoom)), v.Y + v.top + int(math.Round(v.offset.Y+p.Y*v.zoom))
}

// SetView sets the origin offset in screen pixels and clamps magnification to 10–1600%.
func (v *ZoomView) SetView(dx, dy, zoom float64) {
	if math.IsNaN(dx+dy+zoom) || math.IsInf(dx+dy+zoom, 0) {
		return
	}
	v.offset = Point{dx, dy}
	v.zoom = min(16, max(0.1, zoom))
	v.Relayout()
	v.Invalidate()
}

// Wheel pans with touch movement and zooms around the pointer for wheel notches.
func (v *ZoomView) Wheel(e *kit.InputEvent) int {
	if e.Mods&kit.FromTouch != 0 {
		if v.mode == idle {
			notch := float32(2 * kit.Unit())
			v.SetView(v.offset.X-float64(e.WheelX*notch), v.offset.Y+float64(e.WheelY*notch), v.zoom)
		}

		return 1
	}
	steps := float64(e.WheelY)
	if steps == 0 {
		steps = float64(e.Delta)
	}
	if steps == 0 {
		return 0
	}

	return v.zoomAt(e, math.Pow(1.2, steps))
}

// Gesture handles trackpad magnification about its focal point.
func (v *ZoomView) Gesture(e *kit.InputEvent, kind int, amount float32) int {
	if kind != kit.GestureMagnify {
		return 0
	}

	return v.zoomAt(e, 1+float64(amount))
}

func (v *ZoomView) zoomAt(e *kit.InputEvent, factor float64) int {
	if v.mode != idle {
		return 1
	}
	p := v.World(e.X, e.Y)
	z := min(16, max(0.1, v.zoom*factor))
	v.SetView(v.offset.X+p.X*(v.zoom-z), v.offset.Y+p.Y*(v.zoom-z), z)

	return 1
}

func (v *ZoomView) content() kit.Rect {
	return kit.R(v.X+v.left, v.Y+v.top, v.W-v.left, v.H-v.top)
}
