// SPDX-License-Identifier: GPL-3.0-or-later

// Package lamp draws a switchable light bulb.
package lamp

import (
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
)

// #region lamp-state

// Lamp holds the shape and lighting of a single bulb.
type Lamp struct {
	rasm.Base

	On     bool
	Size   float32
	Height float32
	Glow   float32
	Hue    float32
}

// Init prepares the lamp at its final address.
func (l *Lamp) Init() {
	if l.Widget() != nil {
		return
	}

	if l.Size == 0 {
		l.Size = 1
	}

	if l.Height == 0 {
		l.Height = 1
	}

	rasm.InitBase(l)
}

// WidgetInfo marks the lamp as interactive.
func (*Lamp) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:  "lamp",
		Flags: rasm.ClsInteractive,
	}
}

// LayoutWidget reserves six by seven UI units.
func (l *Lamp) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		rasm.AllowScrollTranslation(l)

		return 0, 0
	}

	unit := rd.LayoutUnit()

	return 6 * unit, 7 * unit
}

// #endregion lamp-state

// #region lamp-press

// Press toggles the bulb and requests a redraw.
func (l *Lamp) Press(*input.Event) int {
	l.On = !l.On
	l.Invalidate()

	return 1
}

// #endregion lamp-press

// #region lamp-draw

// Draw paints the bulb and its glow when lit.
func (l *Lamp) Draw(rd *rasm.Renderer) {
	size := min(l.W, l.H)
	if size <= 0 {
		return
	}

	r := rd.R
	u := float32(size) / 7 * l.Size
	x := float32(l.X) + float32(l.W)/2
	neck := .86 * l.Height
	y := float32(l.Y) + float32(l.H)/2 - (.12+neck/2)*u

	glass := [4]float32{.47, .52, .57, 1}
	wire := [4]float32{.22, .25, .29, 1}
	metal := [4]float32{.62, .65, .68, 1}

	if l.On {
		glass = lampColor(l.Hue, .36, 1)
		wire = lampColor(l.Hue, .06, .60)

		halo := lampColor(l.Hue, .1, 1)

		halo[3] = .045 * l.Glow

		for i := range 12 {
			radius := (2.7 - .12*float32(i)) * u
			r.Circle(x, y, radius, 0, halo)
		}
	}

	r.Circle(x, y, 1.35*u, 0, glass)
	r.FillRect(x-.78*u, y+.94*u, 1.56*u, neck*u, glass)

	base := .94 + neck
	line := func(a, b, c, d float32) {
		r.Line(x+a*u, y+b*u, x+c*u, y+d*u, .085*u, wire)
	}
	line(-.22, base, -.53, .02)
	line(-.53, .02, 0, .38)
	line(0, .38, .53, .02)
	line(.53, .02, .22, base)

	for i := range 3 {
		top := y + (base+.05+.23*float32(i))*u
		r.FillRect(x-.55*u, top, 1.1*u, .16*u, metal)
	}

	r.FillRect(x-.28*u, y+(base+.75)*u, .56*u, .15*u, metal)
}

// #endregion lamp-draw

func lampColor(degrees, low, high float32) [4]float32 {
	h := float64(degrees / 60)
	channel := func(v float64) float32 {
		return low + (high-low)*float32(min(max(v, 0), 1))
	}

	return [4]float32{
		channel(math.Abs(h-3) - 1),
		channel(2 - math.Abs(h-2)),
		channel(2 - math.Abs(h-4)),
		1,
	}
}
