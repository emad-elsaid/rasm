// SPDX-License-Identifier: GPL-3.0-or-later

// Package zoomview provides a zoomable workspace for a widget subtree.
package zoomview

import (
	"fmt"
	"image"
	"iter"
	"math"
	"slices"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Point is a position in unzoomed content pixels.
type Point struct {
	X, Y float64
}

// ZoomView clips a child and keeps annotations in its local coordinate system.
type ZoomView struct {
	rasm.Base

	caption text.Text
	scene   rasm.ChildList

	Content            rasm.Widget
	Rulers             bool
	GuidesX, GuidesY   []float64
	OnMeasure          func(from, to Point, distance float64)
	OnSelect           func(Selection)
	Scale              float64
	offset             Point
	viewport           rasm.Rect
	inset              int
	mode               tool
	start, end, before Point
	path               Selection
	selected           Selection
	measurement        Selection
}

type tool int

// Selection is an implicitly closed box or freehand polygon in content coordinates.
type Selection []Point

const (
	idle tool = iota
	pan
	measure
	box
	lasso
	vertical
	horizontal
)

// Init binds the zoomview at its final address.
func (v *ZoomView) Init() {
	if v.Widget() != nil {
		return
	}

	rasm.InitBase(v, &v.scene)
	v.caption.Meta.SetDecorative()

	v.GuidesX = slices.Clone(v.GuidesX)
	v.GuidesY = slices.Clone(v.GuidesY)

	if v.Scale > 0 {
		v.Scale = min(16, max(0.1, v.Scale))
	} else {
		v.Scale = 1
	}

	if v.Content != nil {
		v.Add(v.Content)

		v.Content = nil
	}
}

// Add installs the scene in an empty viewport.
func (v *ZoomView) Add(child rasm.Widget) bool {
	return v.scene.ChildCount() == 0 && v.scene.Add(child)
}

// ChildCount includes the optional scene and the ruler caption.
func (v *ZoomView) ChildCount() int {
	return v.scene.ChildCount() + 1
}

// Child returns the scene followed by the ruler caption.
func (v *ZoomView) Child(i int) rasm.Widget {
	if i == v.scene.ChildCount() {
		return &v.caption
	}

	return v.scene.Child(i)
}

// Metadata enables middle-button navigation over interactive descendants.
func (*ZoomView) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "zoomview",
		A11yRole: a11y.RoleGroup,
		Flags:    rasm.FlagInteractive | rasm.FlagExtraButtons | rasm.FlagTouchPress | rasm.FlagPreciseWheel,
	}
}

// Layout reserves a viewport independent of the content extent.
func (v *ZoomView) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 16 * rd.LayoutUnit(), 10 * rd.LayoutUnit()
}

// Placed scales both child bounds and renderer-local widget metrics.
func (v *ZoomView) Placed(rd *rasm.Renderer) {
	v.viewport = v.LayoutRect
	v.inset = 0

	if v.Rulers {
		restore := v.caption.UseScale(rd)
		width := max(2*rd.LayoutUnit(), scalar.Ceil(v.caption.Width(rd, "888"))+float32(2*rd.Pad()))

		v.viewport.Xmin += min(v.viewport.W(), width)

		v.viewport.Ymin += min(v.viewport.H(), rd.RowHeight())

		r := v.viewport.Snap()
		for pos, label := range v.ticks(rd, v.offset.Y, r.Dy()) {
			y := r.Min.Y + pos

			if y < r.Min.Y || y+int(scalar.Ceil(rd.RowHeight())) > r.Max.Y {
				continue
			}

			width := int(scalar.Ceil(v.caption.Width(rd, label))) + 2*rd.Pad()

			v.inset = max(v.inset, width-(r.Min.X-v.X))
		}

		v.inset = min(v.inset, r.Dx())

		restore()
	}

	child := v.contentChild()
	if child == nil {
		return
	}

	w, h := rasm.Natural(child, rd)
	x, y := v.viewport.Xmin+float32(v.offset.X), v.viewport.Ymin+float32(v.offset.Y)

	prev := rd.ViewScale

	rd.ViewScale = rd.Scale() * float32(v.Scale)
	rasm.Arrange(child, x, y, max(1, w*float32(v.Scale)), max(1, h*float32(v.Scale)), rd)

	rd.ViewScale = prev
}

// Hit reserves ruler strips for guide creation and lets interactive children take ordinary clicks.
func (v *ZoomView) Hit(x, y int) *rasm.Base {
	if !v.Contains(x, y) {
		return nil
	}

	if child := v.contentChild(); child != nil && image.Pt(x, y).In(v.content()) {
		if hit := rasm.Hit(child, x, y); hit != nil {
			return hit
		}
	}

	return &v.Base
}

// Zoom returns the current magnification.
func (v *ZoomView) Zoom() float64 {
	return v.Scale
}

// World maps window pixels to unzoomed content coordinates.
func (v *ZoomView) World(x, y int) Point {
	return Point{
		(float64(x) - float64(v.viewport.Xmin) - v.offset.X) / v.Scale,
		(float64(y) - float64(v.viewport.Ymin) - v.offset.Y) / v.Scale,
	}
}

// Window rounds a content position to the nearest window pixel.
func (v *ZoomView) Window(p Point) (px, py int) {
	x := float64(v.viewport.Xmin) + v.offset.X + p.X*v.Scale
	y := float64(v.viewport.Ymin) + v.offset.Y + p.Y*v.Scale

	return int(math.Round(x)), int(math.Round(y))
}

// SetView sets the origin offset in screen pixels and clamps magnification to 10–1600%.
func (v *ZoomView) SetView(dx, dy, zoom float64) {
	if math.IsNaN(dx+dy+zoom) || math.IsInf(dx+dy+zoom, 0) {
		return
	}

	v.offset = Point{dx, dy}
	v.Scale = min(16, max(0.1, zoom))
	v.Relayout()
	v.Invalidate()
}

// Wheel pans with touch movement and zooms around the pointer for wheel notches.
func (v *ZoomView) Wheel(e *input.Event) int {
	if e.Mods&input.FromTouch != 0 {
		if v.mode == idle {
			notch := float32(2 * v.Ctx().Unit())
			v.SetView(v.offset.X-float64(e.WheelX*notch), v.offset.Y+float64(e.WheelY*notch), v.Scale)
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
func (v *ZoomView) Gesture(e *input.Event, kind int, amount float32) int {
	if kind != input.GestureMagnify {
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
	if v.Rulers {
		v.ruler(rd, r, true)
		v.ruler(rd, r, false)
	}

	if rd.ClipVisible(r) && r.Dx() > 0 && r.Dy() > 0 {
		rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
		rd.Fill(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rd.Theme.NodeBack)

		prev := rd.ViewScale

		rd.ViewScale = rd.Scale() * float32(v.Scale)
		if child := v.contentChild(); child != nil {
			rasm.DrawTree(child, rd)
		}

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
	v.GuidesX = nil
	v.GuidesY = nil
	v.Invalidate()
}

// Press starts a pan, modified selection, measurement or ruler guide.
func (v *ZoomView) Press(e *input.Event) int {
	v.before = v.offset
	v.start = v.World(e.X, e.Y)

	r := v.content()

	switch {
	case e.Button == 2 && e.Mods&(input.Shift|input.Ctrl|input.Alt) == 0:
		v.mode = pan
	case e.X < r.Min.X && e.Y < r.Min.Y:
		v.Clear()

		return 1
	case e.X < r.Min.X:
		v.mode = vertical
	case e.Y < r.Min.Y:
		v.mode = horizontal
	case e.Alt():
		v.mode = measure
	case e.Ctrl():
		v.mode = lasso
	case e.Shift():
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
func (v *ZoomView) Drag(e *input.Event) int {
	if v.mode == idle {
		return 0
	}

	if v.mode == pan {
		v.SetView(v.before.X+float64(e.Dx), v.before.Y+float64(e.Dy), v.Scale)

		return 1
	}

	r := v.content()

	v.end = v.World(scalar.Clamp(e.X, r.Min.X, r.Max.X-1), scalar.Clamp(e.Y, r.Min.Y, r.Max.Y-1))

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
func (v *ZoomView) Release(e *input.Event) int {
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
		if f := v.OnMeasure; f != nil {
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

		if f := v.OnSelect; f != nil {
			f(v.Selection())
		}
	case vertical, horizontal:
		if image.Pt(e.X, e.Y).In(v.content()) {
			if mode == vertical {
				v.GuidesX = append(v.GuidesX, b.X)
			} else {
				v.GuidesY = append(v.GuidesY, b.Y)
			}
		}
	}

	return 1
}

// Cancel discards a preview and restores the origin after an interrupted pan.
func (v *ZoomView) Cancel() {
	if v.mode == pan {
		v.SetView(v.before.X, v.before.Y, v.Scale)
	}

	v.mode = idle
	v.path = nil
	v.Invalidate()
}

func (v *ZoomView) zoomAt(e *input.Event, factor float64) int {
	if v.mode != idle {
		return 1
	}

	p := v.World(e.X, e.Y)
	z := min(16, max(0.1, v.Scale*factor))
	v.SetView(v.offset.X+p.X*(v.Scale-z), v.offset.Y+p.Y*(v.Scale-z), z)

	return 1
}

func (v *ZoomView) contentChild() *rasm.Base {
	if child := v.scene.ChildBase(0); child != nil && child.Parent() == &v.Base {
		return child
	}

	return nil
}

func (v *ZoomView) content() image.Rectangle {
	r := v.viewport.Snap()

	r.Min.X += v.inset

	return r
}

func (v *ZoomView) ticks(rd *rasm.Renderer, offset float64, length int) iter.Seq2[int, string] {
	step := math.Exp2(math.Ceil(math.Log2(float64(3*rd.Unit()) / v.Scale)))
	first := math.Ceil(-offset / (step * v.Scale))
	count := int(float64(length)/(step*v.Scale)) + 1

	return func(yield func(int, string) bool) {
		for i := range count {
			value := (first + float64(i)) * step
			pos := int(math.Round(offset + value*v.Scale))

			if !yield(pos, strconv.FormatFloat(value, 'f', 0, 64)) {
				return
			}
		}
	}
}

func (v *ZoomView) ruler(rd *rasm.Renderer, r image.Rectangle, across bool) {
	defer v.caption.UseScale(rd)()

	offset, length := v.offset.Y, r.Dy()
	end := r.Min.Y

	if across {
		offset, length = v.offset.X-float64(v.inset), r.Dx()
		end = r.Min.X
	}

	for pos, label := range v.ticks(rd, offset, length) {
		width := int(scalar.Ceil(v.caption.Width(rd, label))) + 2*rd.Pad()

		if across {
			x := r.Min.X + pos

			rd.Fill(float32(x), float32(r.Min.Y-6), 1, 6, rd.Theme.Text)

			left := x + 2

			if left < end || left+width > r.Max.X {
				continue
			}

			box := rasm.Pixels(left, v.Y, width, r.Min.Y-v.Y)
			v.caption.Paint(rd, box, label, rd.Theme.Text, rasm.AlignLeft, rd.Pad())

			end = left + width
		} else {
			y := r.Min.Y + pos

			rd.Fill(float32(r.Min.X-6), float32(y), 6, 1, rd.Theme.Text)

			height := int(scalar.Ceil(rd.RowHeight()))

			if width > r.Min.X-v.X || y < end || y+height > r.Max.Y {
				continue
			}

			box := rasm.Pixels(v.X, y, r.Min.X-v.X, height)
			v.caption.Paint(rd, box, label, rd.Theme.Text, rasm.AlignLeft, rd.Pad())

			end = y + height
		}
	}
}

func (v *ZoomView) overlay(rd *rasm.Renderer, r image.Rectangle) {
	for _, x := range v.GuidesX {
		v.guide(rd, r, Point{X: x}, true)
	}

	for _, y := range v.GuidesY {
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

func (v *ZoomView) guide(rd *rasm.Renderer, r image.Rectangle, p Point, verticalLine bool) {
	x, y := v.Window(p)
	color := colors.RGBAAlpha(rd.Theme.NodeActive, 0.8)

	if verticalLine {
		rd.FillF(float32(x), float32(r.Min.Y), 1, float32(r.Dy()), color)

		return
	}

	rd.FillF(float32(r.Min.X), float32(y), float32(r.Dx()), 1, color)
}

func (v *ZoomView) segment(rd *rasm.Renderer, a, b Point) {
	x, y := v.Window(a)
	u, w := v.Window(b)
	rd.R.Line(float32(x), float32(y), float32(u), float32(w), 2, colors.RGBA(rd.Theme.NodeSelected))
}

func (v *ZoomView) distance(rd *rasm.Renderer, r image.Rectangle, a, b Point) {
	v.segment(rd, a, b)

	x, y := v.Window(a)
	u, w := v.Window(b)

	rd.Fill(float32(x-3), float32(y-3), 6, 6, rd.Theme.NodeSelected)
	rd.Fill(float32(u-3), float32(w-3), 6, 6, rd.Theme.NodeSelected)

	title := fmt.Sprintf("%.2f px", math.Hypot(b.X-a.X, b.Y-a.Y))
	width, height := int(text.PlainWidth(rd, title))+12, scalar.IRound(rd.RowHeight())
	left, top := (x+u-width)/2, (y+w)/2-height-5

	if left+width < r.Min.X || left >= r.Max.X || top+height < r.Min.Y || top >= r.Max.Y {
		return
	}

	left = max(r.Min.X, min(left, r.Max.X-width))
	top = max(r.Min.Y, min(top, r.Max.Y-height))
	rd.Fill(float32(left), float32(top), float32(width), float32(height), rd.Theme.NodeBody)
	v.caption.Paint(rd, rasm.Pixels(left, top, width, height), title, rd.Theme.Text, rasm.AlignCenter, rd.Pad())
}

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
	return Point{nearest(p.X, v.GuidesX, 6/v.Scale), nearest(p.Y, v.GuidesY, 6/v.Scale)}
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
