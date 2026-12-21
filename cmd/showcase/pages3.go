// Media and custom-node pages.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/button"
	canvasw "github.com/emad-elsaid/rasm/widgets/canvas"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/label"
	videow "github.com/emad-elsaid/rasm/widgets/video"
)

func (d *demo) mediaPage() rasm.Widget {
	if !d.assets.ready() {
		reason := "unknown error"
		if d.assetErr != nil {
			reason = d.assetErr.Error()
		}

		return page("Media assets could not be generated: " + reason)
	}

	fits := []string{"fill", "contain", "cover", "none", "scale-down"}

	cells := make([]rasm.Widget, 0, len(fits))
	for _, fit := range fits {
		img := image.New(d.assets.gradient, image.Opt{FS: d.assets.fs, Fit: fit})
		img.SetHeight(5)

		cells = append(cells, column.New(column.Opt{Spacing: new(4)},
			label.New(fit, label.Opt{Fixed: true, Muted: true}),
			img,
		))
	}

	fitPanel := section("Object fit", "One gradient source, five Fit modes: fill, contain, cover, none and scale-down.",
		grid.New(grid.Opt{Spacing: new(8), Columns: new(2)}, cells...),
	)

	still := image.New(d.assets.checker, image.Opt{FS: d.assets.fs, Fit: "contain"})
	still.SetHeight(5)

	anim := image.New(d.assets.anim, image.Opt{FS: d.assets.fs, Fit: "contain"})
	anim.SetHeight(7)

	images := section("Still and animated", "Rasm decodes at the drawn size and keeps GIF frames moving.",
		drow(still, anim),
	)

	videoPanel := d.videoSection()

	return page("Image fitting, animated sources and video playback.", fitPanel, images, videoPanel)
}

func (d *demo) videoSection() rasm.Widget {
	video := videow.New(bytes.NewReader(d.assets.video), videow.Opt{
		Autoplay: new(false),
		Loop:     true,
		Muted:    true,
		Fit:      "cover",
	})
	video.SetGeometry(rasm.Geom{Reqh: 7 * rasm.Unit()})

	videoPanel := section("Video", "Use the buttons below the video to play, pause or seek.",
		video,
		fixedRow(
			button.New("Play", button.Opt{Icon: icons.Play(), OnClick: func() {
				video.Video().Play()
				d.flash("video state → %d", video.Video().State())
			}}),
			button.New("Pause", button.Opt{Icon: icons.Pause(), Flat: true, OnClick: func() {
				video.Video().Pause()
				d.flash("video state → %d", video.Video().State())
			}}),
			button.New("Seek 2 s", button.Opt{Flat: true, OnClick: func() {
				video.Video().Seek(2 * time.Second)
				d.flash("video seek 2 s")
			}}),
		),
	)

	return videoPanel
}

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

func newBounceState() *bounceState {
	s := &bounceState{}
	rasm.InitBase(s)

	s.Meta = rasm.Metadata{Name: "bounce", Flags: rasm.ClsInteractive, Caps: rasm.CapPreciseWheel}

	colors := [][4]float32{
		{0.95, 0.35, 0.45, 1},
		{0.35, 0.80, 0.95, 1},
		{0.60, 0.55, 0.95, 1},
		{0.95, 0.75, 0.30, 1},
	}
	for i := range 4 {
		s.balls = append(s.balls, ball{
			x: 40 + float32(i)*90, y: 50 + float32(i%2)*40,
			vx: float32(90 + i*23), vy: float32(70 + i*17),
			r: float32(13 + i*3), c: colors[i],
		})
	}

	return s
}

func (*bounceState) Measure(*rasm.Renderer) (int, int) {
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

func (state *bounceState) Press(e *rasm.InputEvent) int {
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
	state.demo.flash("custom ball spawned at %.0f,%.0f", x, y)

	return 1
}

func (state *bounceState) Wheel(e *rasm.InputEvent) int {
	state.demo.flash("custom wheel %.1f", e.WheelY)

	return 1
}

func (s *bounceState) step(w, h float32) {
	now := time.Now()
	dt := float32(0.016)

	if !s.last.IsZero() {
		dt = float32(now.Sub(s.last).Seconds())
		if dt > 0.05 {
			dt = 0.05
		}
	}

	s.last = now
	for i := range s.balls {
		b := &s.balls[i]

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

func (d *demo) customPage() rasm.Widget {
	bounce := newBounceState()

	bounce.demo = d
	bounce.SetHeight(8)

	custom := section(
		"Custom node",
		"A custom widget: Frame asks for the next 16 ms, Draw paints into the raster, Press and Wheel handle input.",
		bounce,
	)

	drawPanel := canvasSection()

	marks := []icons.Icon{
		icons.MeshCube(), icons.CameraData(), icons.Light(), icons.Material(), icons.SceneData(), icons.ImageData(),
		icons.FileFolder(), icons.Preferences(), icons.Play(), icons.Pause(), icons.Checkmark(), icons.X(),
	}

	chips := make([]rasm.Widget, 0, len(marks))
	for _, name := range marks {
		chips = append(chips, label.New(name.Name(), label.Opt{
			Fixed: true,
			Icon:  name,
			Muted: true,
		}))
	}

	iconPanel := section("Icons", "Built-in icons in labels and buttons.",
		grid.New(grid.Opt{Spacing: new(6), Columns: new(4)}, chips...),
	)

	green := rasm.Color3(0.18, 0.55, 0.32)
	amber := rasm.Color3(0.85, 0.55, 0.15)
	plugin := section("Widget plugin", "widgets/badge is a separate package; Rasm does not import it.",
		fixedRow(
			badge.New("ready", badge.Opt{Color: &green}),
			badge.New("build 42", badge.Opt{Color: &amber}),
		),
	)

	return page(
		"Escape hatches: a widget plugin, a custom node painting its own pixels, the display-list canvas and the icon set.",
		plugin,
		custom,
		drawPanel,
		iconPanel,
	)
}

func canvasSection() rasm.Widget {
	canvas := canvasw.New(canvasw.Opt{})
	canvas.SetHeight(10)

	blue := [4]float32{0.28, 0.45, 0.70, 1}
	text := [4]float32{0.94, 0.94, 0.97, 1}

	canvas.AddItem(&canvasw.Item{
		ID: 1, Type: canvasw.ItemRoundrect, Coords: []float32{16, 8, 520, 82},
		Radius: 10, Fill: blue, Outline: [4]float32{1, 1, 1, 0.25}, Width: 1,
	})
	canvas.AddItem(&canvasw.Item{
		ID: 2, Type: canvasw.ItemText, Coords: []float32{34, 30},
		Text: "display-list canvas", Size: 18, Fill: text, Anchor: rasm.AnchorN | rasm.AnchorW,
	})
	canvas.AddItem(&canvasw.Item{
		ID: 3, Type: canvasw.ItemOval, Coords: []float32{34, 52, 100, 80},
		Fill: [4]float32{0.10, 0.60, 0.40, 1}, Outline: [4]float32{0.85, 0.95, 0.90, 1}, Width: 2,
	})
	canvas.AddItem(&canvasw.Item{
		ID: 4, Type: canvasw.ItemPolygon, Coords: []float32{560, 20, 620, 20, 590, 78},
		Fill: [4]float32{0.85, 0.75, 0.15, 1}, Outline: [4]float32{1, 1, 1, 0.5}, Width: 1,
	})

	drawPanel := section("Canvas", "The display list is a retained list of shapes, text and images drawn in one go.",
		canvas,
	)

	return drawPanel
}
