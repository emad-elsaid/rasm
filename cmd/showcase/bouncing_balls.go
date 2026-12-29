// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/canvas"
)

type ball struct {
	x, y, vx, vy, r float32
	c               [4]float32
}

type bounceState struct {
	rasm.Base

	demo  *demo
	balls []ball
	last  time.Time
}

func (state *bounceState) Init() {
	if state.Widget() != nil {
		return
	}

	rasm.InitBase(state)

	state.Meta = rasm.Metadata{Name: "bounce", Flags: rasm.ClsInteractive, Caps: rasm.CapPreciseWheel}

	colors := [][4]float32{
		{0.95, 0.35, 0.45, 1},
		{0.35, 0.80, 0.95, 1},
		{0.60, 0.55, 0.95, 1},
		{0.95, 0.75, 0.30, 1},
	}
	for i := range 4 {
		state.balls = append(state.balls, ball{
			x: 40 + float32(i)*90, y: 50 + float32(i%2)*40,
			vx: float32(90 + i*23), vy: float32(70 + i*17),
			r: float32(13 + i*3), c: colors[i],
		})
	}
}

func (state *bounceState) LayoutWidget(_ *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		rasm.AllowScrollTranslation(state)

		return 0, 0
	}

	return 600, 150
}

func (state *bounceState) Frame() {
	if state.W > 0 && state.H > 0 {
		state.step(float32(state.W), float32(state.H))
	}

	state.Invalidate() // immediate-mode frame: damage the whole node
	state.RequestFrame(16 * time.Millisecond)
}

func (state *bounceState) Draw(rd *rasm.Renderer) {
	r := rd.R
	if r == nil {
		return
	}

	rd.ClipPush(state.X, state.Y, state.W, state.H)

	defer rd.ClipPop()

	x, y := float32(state.X), float32(state.Y)
	w, h := float32(state.W), float32(state.H)
	r.FillRect(x, y, w, h, [4]float32{0.055, 0.065, 0.085, 1})
	r.DrawText(x+12, y+22, "custom node · click to spawn a ball", 12, [4]float32{0.65, 0.70, 0.80, 1})

	for _, b := range state.balls {
		r.Circle(x+b.x, y+b.y, b.r, 0, b.c)
	}
}

func (state *bounceState) Press(e *input.Event) int {
	x, y := float32(e.Lx), float32(e.Ly)

	state.balls = append(state.balls, ball{
		x: x, y: y, vx: float32(60 + len(state.balls)*11),
		vy: float32(-40 - len(state.balls)*7), r: 12,
		c: [4]float32{0.35, 0.85, 0.55, 1},
	})

	if len(state.balls) > 60 {
		state.balls = state.balls[len(state.balls)-60:]
	}

	state.Invalidate()
	state.demo.flashf("custom ball spawned at %.0f,%.0f", x, y)

	return 1
}

func (state *bounceState) Wheel(e *input.Event) int {
	state.demo.flashf("custom wheel %.1f", e.WheelY)

	return 1
}

func (state *bounceState) step(w, h float32) {
	now := time.Now()
	dt := float32(0.016)

	if !state.last.IsZero() {
		dt = float32(now.Sub(state.last).Seconds())
		if dt > 0.05 {
			dt = 0.05
		}
	}

	state.last = now
	for i := range state.balls {
		b := &state.balls[i]

		b.x += b.vx * dt
		b.y += b.vy * dt

		if b.x < b.r {
			b.x, b.vx = b.r, -b.vx
		}

		if b.x > w-b.r {
			b.x, b.vx = w-b.r, -b.vx
		}

		if b.y < b.r {
			b.y, b.vy = b.r, -b.vy
		}

		if b.y > h-b.r {
			b.y, b.vy = h-b.r, -b.vy
		}
	}
}

func canvasSection() rasm.Widget {
	canvasWidget := rasm.Init(&canvas.Canvas{})
	canvasWidget.SetHeight(10)

	blue := [4]float32{0.28, 0.45, 0.70, 1}
	text := [4]float32{0.94, 0.94, 0.97, 1}

	canvasWidget.AddItem(&canvas.Item{
		ID: 1, Type: canvas.ItemRoundrect, Coords: []float32{16, 8, 520, 82},
		Radius: 10, Fill: blue, Outline: [4]float32{1, 1, 1, 0.25}, Width: 1,
	})
	canvasWidget.AddItem(&canvas.Item{
		ID: 2, Type: canvas.ItemText, Coords: []float32{34, 30},
		Text: "display-list canvas", Size: 18, Fill: text, Anchor: rasm.AnchorN | rasm.AnchorW,
	})
	canvasWidget.AddItem(&canvas.Item{
		ID: 3, Type: canvas.ItemOval, Coords: []float32{34, 52, 100, 80},
		Fill: [4]float32{0.10, 0.60, 0.40, 1}, Outline: [4]float32{0.85, 0.95, 0.90, 1}, Width: 2,
	})
	canvasWidget.AddItem(&canvas.Item{
		ID: 4, Type: canvas.ItemPolygon, Coords: []float32{560, 20, 620, 20, 590, 78},
		Fill: [4]float32{0.85, 0.75, 0.15, 1}, Outline: [4]float32{1, 1, 1, 0.5}, Width: 1,
	})

	drawPanel := section("Canvas", "The display list is a retained list of shapes, text and images drawn in one go.",
		canvasWidget,
	)

	return drawPanel
}
