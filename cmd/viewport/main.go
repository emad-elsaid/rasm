//go:build linux || (js && wasm)

// SPDX-License-Identifier: GPL-3.0-or-later

// Command viewport renders Suzanne in a draggable OpenGL ES or WebGL widget.
package main

import (
	"log"
	"math"
	"runtime"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/custom"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
)

type viewport struct {
	target                    gpu.Target
	scene                     *scene
	play                      *button.Button
	stop                      func()
	err                       error
	last                      time.Time
	yaw, pitch, zoom          float32
	x, y                      float32
	spinning, dragging, dirty bool
}

func main() {
	renderer := "webgl"
	if runtime.GOOS == "linux" {
		renderer = "gl"
		if err := host.SetHost("x11"); err != nil {
			log.Fatal(err)
		}
	}
	if err := host.SetRenderer(renderer); err != nil {
		log.Fatal(err)
	}
	a, v := newDemo()
	err := a.Run()
	a.Close()
	if err != nil {
		log.Fatal(err)
	}
	if v.err != nil {
		log.Fatal(v.err)
	}
}

func newDemo() (*app.App, *viewport) {
	view := custom.New()
	v := &viewport{zoom: 1, yaw: -0.35, pitch: 0.12, spinning: true}
	view.SetContent(v)
	view.SetFill(true)
	v.play = button.New("Pause", button.Opt{OnClick: func() {
		v.spin(view, !v.spinning)
	}})
	reset := button.New("Front", button.Opt{OnClick: func() {
		v.spin(view, false)
		v.yaw, v.pitch, v.zoom = 0, 0, 1
		v.dirty = true
		view.Invalidate()
	}})
	hint := label.New("Suzanne   /   Drag to orbit", label.Opt{})
	hint.SetWeight(5)
	bar := row.New(row.Opt{}, hint, v.play, reset)

	a := app.NewAppWith("Suzanne — 3D viewport", [2]int{800, 600}, app.AppOpts{}, bar, view)
	a.Root.SetFill(true)
	v.stop = a.Close

	return a, v
}

func (*viewport) NaturalSize() (int, int) {
	return 160, 120
}

func (v *viewport) Frame(w *custom.Custom) {
	if !v.spinning {
		return
	}
	now := time.Now()
	if !v.last.IsZero() {
		v.yaw += float32(min(now.Sub(v.last).Seconds(), 0.1)) * 0.48
	}
	v.last = now
	v.dirty = true
	w.Invalidate()
	w.RequestFrame(time.Second / 60)
}

func (v *viewport) Event(w *custom.Custom, e *kit.CustomEvent) int {
	switch e.Type {
	case kit.CustomPress:
		v.spin(w, false)
		v.dragging, v.x, v.y = true, e.X, e.Y

		return 1
	case kit.CustomRelease, kit.CustomBlur:
		v.dragging = false

		return 1
	case kit.CustomMotion:
		if !v.dragging {
			return 0
		}
		v.yaw += (e.X - v.x) * 0.01
		v.pitch = min(1.55, max(-1.55, v.pitch+(e.Y-v.y)*0.01))
		v.x, v.y = e.X, e.Y
	case kit.CustomWheel:
		v.zoom = min(3, max(0.35, v.zoom*float32(math.Exp(float64(e.WheelY)*0.1))))
	default:
		return 0
	}
	v.dirty = true
	w.Invalidate()

	return 1
}

func (v *viewport) Draw(_ *custom.Custom, r *gpu.Raster, rect [4]int) {
	if err := v.composite(r, rect); err != nil {
		v.err = err
		v.stop()
	}
}

func (v *viewport) Free(_ *custom.Custom) {
	if v.scene != nil {
		v.target.Device().Retire(v.scene.close)
		v.scene = nil
	}
	if v.target != nil {
		v.target.Close()
		v.target = nil
	}
}

func (v *viewport) spin(w *custom.Custom, on bool) {
	if v.spinning == on {
		return
	}
	v.spinning = on
	v.last = time.Time{}
	if on {
		v.play.SetText("Pause")
		w.RequestFrame(0)
	} else {
		v.play.SetText("Spin")
	}
}

func (v *viewport) composite(r *gpu.Raster, rect [4]int) error {
	d := r.Device()
	if v.target != nil && v.target.Device() != d {
		v.Free(nil)
	}
	if d == nil {
		return gpu.ErrNoDevice
	}
	w, h := rect[2], rect[3]
	if v.target == nil {
		target, err := d.NewTarget(w, h)
		if err != nil {
			return err
		}
		v.target, v.dirty = target, true
	}
	resized, err := v.target.Resize(w, h)
	if err != nil {
		return err
	}
	if resized || v.dirty {
		v.dirty = true
		if err := v.target.Render(v.render); err != nil {
			return err
		}
		v.dirty = false
	}

	return r.DrawTarget(float32(rect[0]), float32(rect[1]), float32(w), float32(h), v.target, 1)
}
