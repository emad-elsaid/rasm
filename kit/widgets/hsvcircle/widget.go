// SPDX-License-Identifier: GPL-3.0-or-later

// Package hsvcircle implements the HSV color wheel.
package hsvcircle

import (
	"math"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/pickerpart"
)

// HSVCircle maps angle to hue and radius to saturation.
type HSVCircle struct{ pickerpart.Part }

// New connects the wheel to a picker.
func New(picker pickerpart.Picker) *HSVCircle {
	w := &HSVCircle{}
	w.Picker = picker
	kit.InitBase(w)

	return w
}

// WidgetInfo requests a crosshair for interactive wheel selection.
func (*HSVCircle) WidgetInfo() kit.Metadata {
	return pickerpart.Info("hsv_circle")
}

// Press sets hue from angle and saturation from distance to the center.
func (w *HSVCircle) Press(e *kit.InputEvent) int {
	return w.Drag(e)
}

// Drag tracks the pointer around the wheel with red at the bottom.
func (n *HSVCircle) Drag(e *kit.InputEvent) int {
	p := n.Picker
	if p == nil {
		return 0
	}
	hsv := p.HSV()
	// Hue starts at the bottom; screen Y runs downward.
	cx, cy, r := circleGeom(n)
	dx := float32(e.X) - cx
	dy := cy - float32(e.Y)
	hue := float32(math.Atan2(float64(dx), float64(dy)))/(2*math.Pi) + 0.5
	hue -= kit.FloorF(hue)
	dist := float32(math.Sqrt(float64(dx*dx+dy*dy))) / max(1, r)
	p.SetHSV(hue, min(1, dist), hsv[2])

	return 1
}

// Draw paints the hue wheel and marks the current saturation and hue.
func (n *HSVCircle) Draw(rd *kit.Renderer) {
	p := n.Picker
	if p == nil {
		return
	}
	hsv := p.HSV()
	cx, cy, r := circleGeom(n)
	rd.R.HSVCircle(cx, cy, r, hsv[2])
	rd.R.Ellipse(cx, cy, r, r, 1, kit.RGBA(rd.Theme.Regular.Outline))
	// hsvcircle_pos_from_vals: ang = 2 pi h + pi/2, (cos(-ang), sin(-ang))
	ang := 2*float32(math.Pi)*hsv[0] + float32(math.Pi/2)
	rad := kit.ClampF(hsv[1], 0, 1) * r
	n.DrawCursor(rd, cx+float32(math.Cos(float64(-ang)))*rad,
		cy-float32(math.Sin(float64(-ang)))*rad)
}

func circleGeom(n *HSVCircle) (cx, cy, r float32) {
	r = float32(min(n.W, n.H))*0.5 - 1
	cx = float32(n.X) + float32(n.W)*0.5
	cy = float32(n.Y) + float32(n.H)*0.5

	return cx, cy, r
}
