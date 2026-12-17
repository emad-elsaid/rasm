// Media and custom-node pages.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"time"

	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/media"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"

	"github.com/emad-elsaid/bui-go/kit/widgets/badge"
)

func (d *demo) mediaPage() kit.Widget {
	if !d.assets.ready() {
		reason := "unknown error"
		if d.assetErr != nil {
			reason = d.assetErr.Error()
		}

		return page("Media assets could not be generated: " + reason)
	}
	fits := []string{"fill", "contain", "cover", "none", "scale-down"}

	cells := make([]kit.Widget, 0, len(fits))
	for _, fit := range fits {
		img := media.NewImageWith(d.assets.gradient, media.ImageOpts{FS: d.assets.fs, Fit: fit})
		img.SetHeight(5)
		cells = append(cells, kit.NewColumnWith(kit.StackOpts{Spacing: new(4)},
			kit.NewLabel(fit, kit.LabelOpts{Fixed: true, Color: dim()}),
			img,
		))
	}
	fitPanel := section("Object fit", "One gradient source, five Fit modes: fill, contain, cover, none and scale-down.",
		kit.NewGridWith(kit.GridOpts{Spacing: new(8), Columns: new(2)}, cells...),
	)

	still := media.NewImageWith(d.assets.checker, media.ImageOpts{FS: d.assets.fs, Fit: "contain"})
	still.SetHeight(5)
	anim := media.NewImageWith(d.assets.anim, media.ImageOpts{FS: d.assets.fs, Fit: "contain"})
	anim.SetHeight(7)
	images := section("Still and animated", "The kit decodes at the drawn size and keeps GIF frames moving.",
		drow(still, anim),
	)

	videoPanel := d.videoSection()

	return page("Image fitting, animated sources and video playback.", fitPanel, images, videoPanel)
}

func (d *demo) videoSection() kit.Widget {
	video := media.NewVideoWith(d.assets.video, media.VideoOpts{
		FS:       d.assets.fs,
		Autoplay: new(false),
		Loop:     true,
		Muted:    true,
		Controls: true,
		Poster:   d.assets.gradient,
		Fit:      "cover",
	})
	video.SetHeight(7)
	videoPanel := section("Video", "Play the looping H.264 clip, press Space to pause, or drag the timeline to seek.",
		video,
		row(
			controls.NewButton("Play", controls.ButtonOpts{Icon: "PLAY", OnClick: func() {
				video.Video().Play()
				d.flash("video state → %d", video.Video().State())
			}}),
			controls.NewButton("Pause", controls.ButtonOpts{Icon: "PAUSE", Flat: true, OnClick: func() {
				video.Video().Pause()
				d.flash("video state → %d", video.Video().State())
			}}),
			controls.NewButton("Seek 2 s", controls.ButtonOpts{Flat: true, OnClick: func() {
				video.Video().Seek(2)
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
	demo  *demo
	balls []ball
	last  time.Time
}

func newBounceState() *bounceState {
	s := &bounceState{}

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

func (*bounceState) NaturalSize() (int, int) {
	return 600, 150
}

func (state *bounceState) Frame(n *kit.Custom) {
	if n.W > 0 && n.H > 0 {
		state.step(float32(n.W), float32(n.H))
	}
	n.Invalidate() // immediate-mode frame: damage the whole node
	n.RequestFrame(16)
}

func (state *bounceState) Draw(_ *kit.Custom, r *gpu.Raster, rect [4]int) {
	x, y := float32(rect[0]), float32(rect[1])
	w, h := float32(rect[2]), float32(rect[3])
	r.FillRect(x, y, w, h, [4]float32{0.055, 0.065, 0.085, 1})
	r.DrawText(x+12, y+22, "custom node · click to spawn a ball", 12, [4]float32{0.65, 0.70, 0.80, 1})

	for _, b := range state.balls {
		r.Circle(x+b.x, y+b.y, b.r, 0, b.c)
	}
}

func (state *bounceState) Event(n *kit.Custom, e *kit.CustomEvent) int {
	switch e.Type {
	case kit.CustomPress:
		state.balls = append(state.balls, ball{
			x: e.X, y: e.Y, vx: float32(60 + len(state.balls)*11),
			vy: float32(-40 - len(state.balls)*7), r: 12,
			c: [4]float32{0.35, 0.85, 0.55, 1},
		})
		if len(state.balls) > 60 {
			state.balls = state.balls[len(state.balls)-60:]
		}
		n.Invalidate()
		state.demo.flash("custom ball spawned at %.0f,%.0f", e.X, e.Y)

		return 1
	case kit.CustomWheel:
		state.demo.flash("custom wheel %.1f", e.WheelY)

		return 1
	}

	return 0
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

func (d *demo) customPage() kit.Widget {
	state := newBounceState()
	state.demo = d
	bounce := kit.NewCustom()
	bounce.SetContent(state)
	bounce.SetHeight(8)
	custom := section(
		"Custom node",
		"A custom widget: Frame asks for the next 16 ms, Draw paints into the raster, Event handles input.",
		bounce,
	)

	drawPanel := canvasSection()

	icons := []string{
		"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MATERIAL", "SCENE_DATA", "IMAGE_DATA",
		"FILE_FOLDER", "PREFERENCES", "PLAY", "PAUSE", "CHECKMARK", "X",
	}

	chips := make([]kit.Widget, 0, len(icons))
	for _, name := range icons {
		chips = append(chips, kit.NewLabel(name, kit.LabelOpts{
			Fixed: true,
			Icon:  name,
			Color: dim(),
		}))
	}
	iconPanel := section("Icons", "Blender icon names render in labels and buttons; unknown names stay blank.",
		kit.NewGridWith(kit.GridOpts{Spacing: new(6), Columns: new(4)}, chips...),
	)

	green := kit.Color3(0.18, 0.55, 0.32)
	amber := kit.Color3(0.85, 0.55, 0.15)
	plugin := section("Widget plugin", "kit/widgets/badge is a separate package; kit does not import it.",
		row(
			badge.NewBadge("ready", badge.Opts{Color: &green}),
			badge.NewBadge("build 42", badge.Opts{Color: &amber}),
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

func canvasSection() kit.Widget {
	canvas := kit.NewCanvas(kit.Opts{})
	canvas.SetHeight(10)
	blue := [4]float32{0.28, 0.45, 0.70, 1}
	text := [4]float32{0.94, 0.94, 0.97, 1}
	canvas.AddItem(&kit.CanvasItem{
		ID: 1, Type: kit.ItemRoundrect, Coords: []float32{16, 8, 520, 82},
		Radius: 10, Fill: blue, Outline: [4]float32{1, 1, 1, 0.25}, Width: 1,
	})
	canvas.AddItem(&kit.CanvasItem{
		ID: 2, Type: kit.ItemText, Coords: []float32{34, 30},
		Text: "display-list canvas", Size: 18, Fill: text, Anchor: kit.AnchorN | kit.AnchorW,
	})
	canvas.AddItem(&kit.CanvasItem{
		ID: 3, Type: kit.ItemOval, Coords: []float32{34, 52, 100, 80},
		Fill: [4]float32{0.10, 0.60, 0.40, 1}, Outline: [4]float32{0.85, 0.95, 0.90, 1}, Width: 2,
	})
	canvas.AddItem(&kit.CanvasItem{
		ID: 4, Type: kit.ItemPolygon, Coords: []float32{560, 20, 620, 20, 590, 78},
		Fill: [4]float32{0.85, 0.75, 0.15, 1}, Outline: [4]float32{1, 1, 1, 0.5}, Width: 1,
	})
	drawPanel := section("Canvas", "The display list is a retained list of shapes, text and images drawn in one go.",
		canvas,
	)

	return drawPanel
}
