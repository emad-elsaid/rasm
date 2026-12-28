//go:build linux || windows || (darwin && !ios) || (js && wasm)

// SPDX-License-Identifier: GPL-3.0-or-later

// Command viewport renders Suzanne in a draggable native GPU widget.
package main

import (
	"image"
	"log"
	"math"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/viewport"
)

type demo struct {
	view             *viewport.Viewport
	scene            renderer
	play             *button.Button
	stop             func()
	err              error
	last             time.Time
	yaw, pitch, zoom float32
	x, y             float32
	spinning         bool
}

func main() {
	a, v := newDemo()

	w, err := a.Open()
	if err != nil {
		a.App().Close()
		log.Fatal(err)
	}

	v.stop = w.Quit
	if v.err == nil {
		err = a.App().Run()
	}

	a.App().Close()

	if err != nil {
		log.Fatal(err)
	}

	if v.err != nil {
		log.Fatal(v.err)
	}
}

func newDemo() (*app.Window, *demo) {
	v := &demo{zoom: 1, yaw: -0.35, pitch: 0.12, spinning: true}

	v.view = rasm.Init(&viewport.Viewport{
		Render:   v.render,
		Close:    v.close,
		Fallback: v.fail,
		OnFrame:  v.frame,
		OnPress:  v.press,
		OnMove:   v.move,
		OnWheel:  v.wheel,
	})

	v.play = rasm.Init(&button.Button{
		Caption: text.Text{Text: "Pause"},
		OnClick: func() {
			v.spin(!v.spinning)
		},
	})

	reset := rasm.Init(&button.Button{
		Caption: text.Text{Text: "Front"},
		OnClick: func() {
			v.spin(false)

			v.yaw, v.pitch, v.zoom = 0, 0, 1
			v.invalidateScene()
		},
	})
	hint := rasm.Init(&text.Text{Text: "Suzanne   /   Drag to orbit"})

	bar := rasm.Init(&row.Row{Items: []flex.Item{flex.Portion(5)}, Content: []rasm.Widget{hint, v.play, reset}})

	root := rasm.Init(&column.Column{
		Padding: 8,
		Spacing: 6,
		Items:   []flex.Item{{}, {Grow: 1}},
		Content: []rasm.Widget{bar, v.view},
	})
	a := app.New().NewWindowWith("Suzanne — 3D viewport", [2]int{800, 600}, app.Opts{}, root)
	a.Ctx.OnFree(v.view.Destroy)

	return a, v
}

func (v *demo) invalidateScene() {
	v.view.InvalidateContent()
	v.view.Invalidate()
}

func (v *demo) frame() {
	if !v.spinning {
		return
	}

	now := time.Now()
	if !v.last.IsZero() {
		v.yaw += float32(min(now.Sub(v.last).Seconds(), 0.1)) * 0.48
	}

	v.last = now
	v.invalidateScene()
	v.view.RequestFrame(time.Second / 60)
}

func (v *demo) press(e *input.Event) int {
	v.spin(false)

	v.x, v.y = float32(e.Lx), float32(e.Ly)

	return 1
}

func (v *demo) move(e *input.Event) int {
	if v.view.Ctx().Grab != &v.view.Base {
		return 0
	}

	x, y := float32(e.Lx), float32(e.Ly)

	v.yaw += (x - v.x) * 0.01

	v.pitch = min(1.55, max(-1.55, v.pitch+(y-v.y)*0.01))
	v.x, v.y = x, y
	v.invalidateScene()

	return 1
}

func (v *demo) wheel(e *input.Event) int {
	v.zoom = min(3, max(0.35, v.zoom*float32(math.Exp(float64(e.WheelY)*0.1))))
	v.invalidateScene()

	return 1
}

func (v *demo) fail(_ *rasm.Renderer, _ image.Rectangle, err error) {
	v.err = err
	if v.stop != nil {
		v.stop()
	}
}

func (v *demo) close(d gpu.Device) {
	if v.scene != nil {
		d.Retire(v.scene.close)

		v.scene = nil
	}
}

func (v *demo) spin(on bool) {
	if v.spinning == on {
		return
	}

	v.spinning = on
	v.last = time.Time{}

	if on {
		v.play.Caption.SetText("Pause")
		v.view.RequestFrame(0)
	} else {
		v.play.Caption.SetText("Spin")
	}
}

func (v *demo) render(ctx gpu.Context) error {
	if v.scene == nil {
		s, err := newScene(ctx)
		if err != nil {
			return err
		}

		v.scene = s
	}

	return v.scene.draw(ctx, v.camera(ctx.Target().Size()))
}

func (v *demo) camera(w, h int) camera {
	size := v.zoom * min(2.8*float32(w), 3.45*float32(h))
	sy, cy := math.Sincos(float64(v.yaw))
	sp, cp := math.Sincos(float64(v.pitch))

	return camera{
		rotation: [4]float32{float32(cy), float32(cp), float32(sy), float32(sp)},
		scale:    [2]float32{size / float32(w), size / float32(h)},
	}
}
