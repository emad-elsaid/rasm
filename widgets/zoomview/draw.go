// SPDX-License-Identifier: GPL-3.0-or-later

package zoomview

import (
	"fmt"
	"math"
	"strconv"

	"github.com/emad-elsaid/rasm"
)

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
