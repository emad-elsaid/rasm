// SPDX-License-Identifier: GPL-3.0-or-later

// Package hsvcircle implements the HSV color wheel.
package hsvcircle

import (
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/hsvcontrol"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// HSVCircle maps angle to hue and radius to saturation.
type HSVCircle struct {
	rasm.Base
	hsvcontrol.Control
}

// Picker reads and updates the shared hue, saturation and value.
type Picker interface {
	HSV() [3]float32
	SetHSV(h, s, v float32)
}

// New connects the wheel to a picker.
func New(picker Picker) *HSVCircle {
	w := &HSVCircle{}

	w.Picker = picker
	rasm.InitBase(w)

	return w
}

// WidgetInfo requests a crosshair for interactive wheel selection.
func (*HSVCircle) WidgetInfo() rasm.Metadata {
	return hsvcontrol.Info("hsv_circle")
}

// Press sets hue from angle and saturation from distance to the center.
func (w *HSVCircle) Press(e *input.Event) int {
	return w.Drag(e)
}

// Drag tracks the pointer around the wheel with red at the bottom.
func (n *HSVCircle) Drag(e *input.Event) int {
	p := n.Picker
	if p == nil {
		return 0
	}

	hsv := p.HSV()
	// Hue starts at the bottom; screen Y runs downward.
	cx, cy, r := circleGeom(n)
	dx := float32(e.X) - cx
	dy := cy - float32(e.Y)
	hue := colorfield.Hue(dx, dy)
	dist := float32(math.Sqrt(float64(dx*dx+dy*dy))) / max(1, r)
	p.SetHSV(hue, min(1, dist), hsv[2])

	return 1
}

// Draw paints the hue wheel and marks the current saturation and hue.
func (n *HSVCircle) Draw(rd *rasm.Renderer) {
	p := n.Picker
	if p == nil {
		return
	}

	hsv := p.HSV()
	cx, cy, r := circleGeom(n)
	rd.R.HSVCircle(cx, cy, r, hsv[2])
	rd.R.Ellipse(cx, cy, r, r, 1, colors.RGBA(rd.Theme.Regular.Outline))

	dx, dy := colorfield.Offset(hsv[0], scalar.ClampF(hsv[1], 0, 1)*r)
	n.DrawCursor(rd, n.Pressed(), cx+dx, cy+dy)
}

func circleGeom(n *HSVCircle) (cx, cy, r float32) {
	r = float32(min(n.W, n.H))*0.5 - 1
	cx = float32(n.X) + float32(n.W)*0.5
	cy = float32(n.Y) + float32(n.H)*0.5

	return cx, cy, r
}
