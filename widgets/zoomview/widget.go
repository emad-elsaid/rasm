// SPDX-License-Identifier: GPL-3.0-or-later

// Package zoomview provides a zoomable workspace for a widget subtree.
package zoomview

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
)

// Point is a position in unzoomed content pixels.
type Point struct {
	X, Y float64
}

// ZoomView clips a child and keeps annotations in its local coordinate system.
type ZoomView struct {
	rasm.Base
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
func New(child rasm.Widget, o Opt) *ZoomView {
	o.GuidesX = slices.Clone(o.GuidesX)
	o.GuidesY = slices.Clone(o.GuidesY)

	v := &ZoomView{opt: o, zoom: 1}
	rasm.InitBase(v)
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
func (*ZoomView) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "zoomview",
		A11yRole: rasm.RoleGroup,
		Flags:    rasm.ClsInteractive | rasm.ClsButtons | rasm.ClsDrags,
		Caps:     rasm.CapPreciseWheel,
	}
}

// Measure reserves a viewport independent of the content extent.
func (*ZoomView) Measure(rd *rasm.Renderer) (int, int) {
	return 16 * rd.Unit(), 10 * rd.Unit()
}

// Arrange scales both child bounds and renderer-local widget metrics.
func (v *ZoomView) Arrange(rd *rasm.Renderer) {
	v.left, v.top = 0, 0
	if v.opt.Rulers {
		v.left, v.top = min(v.W, 2*rd.Unit()), min(v.H, rd.Unit())
	}

	if len(v.Kids) == 0 {
		return
	}

	child := v.Kids[0]
	w, h := rasm.Natural(child, rd)
	x, y := v.Window(Point{})
	right, bottom := v.Window(Point{float64(w), float64(h)})

	prev := rd.ViewScale

	rd.ViewScale = rd.Scale() * float32(v.zoom)
	rasm.Arrange(child, x, y, max(1, right-x), max(1, bottom-y), rd)

	rd.ViewScale = prev
}

// Hit reserves ruler strips for guide creation and lets interactive children take ordinary clicks.
func (v *ZoomView) Hit(x, y int) *rasm.Base {
	if !v.Contains(x, y) {
		return nil
	}

	if v.content().Inside(x, y) && len(v.Kids) > 0 {
		if hit := rasm.Hit(v.Kids[0], x, y); hit != nil {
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
func (v *ZoomView) Wheel(e *rasm.InputEvent) int {
	if e.Mods&rasm.FromTouch != 0 {
		if v.mode == idle {
			notch := float32(2 * v.Ctx().Unit())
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
func (v *ZoomView) Gesture(e *rasm.InputEvent, kind int, amount float32) int {
	if kind != rasm.GestureMagnify {
		return 0
	}

	return v.zoomAt(e, 1+float64(amount))
}

// DrawTree clips the scaled subtree and annotations separately from the fixed rulers.
func (v *ZoomView) DrawTree(rd *rasm.Renderer) {
	if !rd.ClipVisible(rasm.NodeRect(&v.Base)) {
		return
	}

	rd.ClipPush(v.X, v.Y, v.W, v.H)
	rd.Fill(float32(v.X), float32(v.Y), float32(v.W), float32(v.H), rd.Theme.NodeBody)

	r := v.content()
	if v.opt.Rulers {
		v.ruler(rd, r, true)
		v.ruler(rd, r, false)
	}

	if rd.ClipVisible(r) && r.W() > 0 && r.H() > 0 {
		rd.ClipPush(r.Xmin, r.Ymin, r.W(), r.H())
		rd.Fill(float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H()), rd.Theme.NodeBack)

		prev := rd.ViewScale

		rd.ViewScale = rd.Scale() * float32(v.zoom)
		rasm.DrawKids(v, rd)

		rd.ViewScale = prev
		v.overlay(rd, r)
		rd.ClipPop()
	}

	rd.ClipPop()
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

	v.end = v.World(core.ClampI(e.X, r.Xmin, r.Xmax-1), core.ClampI(e.Y, r.Ymin, r.Ymax-1))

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

func (v *ZoomView) zoomAt(e *rasm.InputEvent, factor float64) int {
	if v.mode != idle {
		return 1
	}

	p := v.World(e.X, e.Y)
	z := min(16, max(0.1, v.zoom*factor))
	v.SetView(v.offset.X+p.X*(v.zoom-z), v.offset.Y+p.Y*(v.zoom-z), z)

	return 1
}

func (v *ZoomView) content() rasm.Rect {
	return rasm.R(v.X+v.left, v.Y+v.top, v.W-v.left, v.H-v.top)
}

func (v *ZoomView) ruler(rd *rasm.Renderer, r rasm.Rect, across bool) {
	offset, length := v.offset.Y, r.H()
	if across {
		offset, length = v.offset.X, r.W()
	}

	step := math.Exp2(math.Ceil(math.Log2(float64(3*rd.Unit()) / v.zoom)))
	first := math.Ceil(-offset / (step * v.zoom))
	count := int(float64(length)/(step*v.zoom)) + 1

	for i := range count {
		value := (first + float64(i)) * step
		pos := int(math.Round(offset + value*v.zoom))
		label := strconv.FormatFloat(value, 'f', 0, 64)

		if across {
			x := r.Xmin + pos
			rd.Fill(float32(x), float32(r.Ymin-6), 1, 6, rd.Theme.Text)
			rd.TextIn(rasm.R(x+2, v.Y, 3*rd.Unit(), v.top), label, rd.Theme.Text, rasm.AlignLeft, false)
		} else {
			y := r.Ymin + pos
			rd.Fill(float32(r.Xmin-6), float32(y), 6, 1, rd.Theme.Text)
			rd.TextIn(rasm.R(v.X, y, v.left, rd.Unit()), label, rd.Theme.Text, rasm.AlignLeft, false)
		}
	}
}

func (v *ZoomView) overlay(rd *rasm.Renderer, r rasm.Rect) {
	for _, x := range v.opt.GuidesX {
		v.guide(rd, r, Point{X: x}, true)
	}

	for _, y := range v.opt.GuidesY {
		v.guide(rd, r, Point{Y: y}, false)
	}

	poly, line := v.selected, v.measurement
	switch v.mode {
	case idle, pan:
	case vertical, horizontal:
		v.guide(rd, r, v.end, v.mode == vertical)
	case box:
		poly = rectangle(v.start, v.end)
	case lasso:
		poly = v.path
	case measure:
		line = Selection{v.start, v.end}
	}

	if len(poly) > 1 {
		a := poly[len(poly)-1]

		for _, b := range poly {
			v.segment(rd, a, b)

			a = b
		}
	}

	if len(line) == 2 {
		v.distance(rd, r, line[0], line[1])
	}
}

func (v *ZoomView) guide(rd *rasm.Renderer, r rasm.Rect, p Point, verticalLine bool) {
	x, y := v.Window(p)
	color := rasm.RGBAAlpha(rd.Theme.NodeActive, 0.8)

	if verticalLine {
		rd.FillF(float32(x), float32(r.Ymin), 1, float32(r.H()), color)

		return
	}

	rd.FillF(float32(r.Xmin), float32(y), float32(r.W()), 1, color)
}

func (v *ZoomView) segment(rd *rasm.Renderer, a, b Point) {
	x, y := v.Window(a)
	u, w := v.Window(b)
	rd.R.Line(float32(x), float32(y), float32(u), float32(w), 2, rasm.RGBA(rd.Theme.NodeSelected))
}

func (v *ZoomView) distance(rd *rasm.Renderer, r rasm.Rect, a, b Point) {
	v.segment(rd, a, b)

	x, y := v.Window(a)
	u, w := v.Window(b)

	rd.Fill(float32(x-3), float32(y-3), 6, 6, rd.Theme.NodeSelected)
	rd.Fill(float32(u-3), float32(w-3), 6, 6, rd.Theme.NodeSelected)

	label := fmt.Sprintf("%.2f px", math.Hypot(b.X-a.X, b.Y-a.Y))
	width, height := int(rd.TextWidth(label, false))+12, rd.Unit()
	left, top := (x+u-width)/2, (y+w)/2-height-5

	if left+width < r.Xmin || left >= r.Xmax || top+height < r.Ymin || top >= r.Ymax {
		return
	}

	left = max(r.Xmin, min(left, r.Xmax-width))
	top = max(r.Ymin, min(top, r.Ymax-height))
	rd.Fill(float32(left), float32(top), float32(width), float32(height), rd.Theme.NodeBody)
	rd.TextIn(rasm.R(left, top, width, height), label, rd.Theme.Text, rasm.AlignCenter, false)
}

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
