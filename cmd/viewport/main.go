//go:build linux || windows || (darwin && !ios) || (js && wasm)

// SPDX-License-Identifier: GPL-3.0-or-later

// Command viewport renders Suzanne in a draggable native GPU widget.
package main

import (
	"log"
	"math"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
)

type viewport struct {
	kit.Base
	target                    gpu.Target
	scene                     renderer
	unregister                func()
	play                      *button.Button
	stop                      func()
	err                       error
	last                      time.Time
	yaw, pitch, zoom          float32
	x, y                      float32
	spinning, dragging, dirty bool
}

func main() {
	a, v := newDemo()
	w, err := a.Open()
	if err != nil {
		a.Close()
		log.Fatal(err)
	}
	v.stop = w.Quit
	if v.err == nil {
		w.Run()
	}
	a.Close()
	if v.err != nil {
		log.Fatal(v.err)
	}
}

func newDemo() (*app.App, *viewport) {
	v := &viewport{zoom: 1, yaw: -0.35, pitch: 0.12, spinning: true}
	kit.InitBase(v)
	v.Meta = kit.Metadata{
		Name:  "viewport",
		Flags: kit.ClsInteractive | kit.ClsButtons,
		Caps:  kit.CapPointerGrab | kit.CapPreciseWheel,
	}
	v.SetFill(true)
	v.play = button.New("Pause", button.Opt{OnClick: func() {
		v.spin(!v.spinning)
	}})
	reset := button.New("Front", button.Opt{OnClick: func() {
		v.spin(false)
		v.yaw, v.pitch, v.zoom = 0, 0, 1
		v.dirty = true
		v.Invalidate()
	}})
	hint := label.New("Suzanne   /   Drag to orbit", label.Opt{})
	hint.SetWeight(5)
	bar := row.New(row.Opt{}, hint, v.play, reset)

	a := app.NewAppWith("Suzanne — 3D viewport", [2]int{800, 600}, app.AppOpts{}, bar, v)
	a.Root.SetFill(true)
	a.Ctx.OnFree(v.Destroy)

	return a, v
}

func (*viewport) Measure(*kit.Renderer) (int, int) {
	return 160, 120
}

func (v *viewport) Frame() {
	if !v.spinning {
		return
	}
	now := time.Now()
	if !v.last.IsZero() {
		v.yaw += float32(min(now.Sub(v.last).Seconds(), 0.1)) * 0.48
	}
	v.last = now
	v.dirty = true
	v.Invalidate()
	v.RequestFrame(time.Second / 60)
}

func (v *viewport) Press(e *kit.InputEvent) int {
	v.spin(false)
	v.dragging, v.x, v.y = true, float32(e.Lx), float32(e.Ly)
	v.Ctx().Focus = &v.Base

	return 1
}

func (v *viewport) Release(*kit.InputEvent) int {
	v.dragging = false

	return 1
}

func (v *viewport) FinishEdit(bool) {
	v.dragging = false
}

func (v *viewport) PointerMove(e *kit.InputEvent) int {
	if !v.dragging {
		return 0
	}
	x, y := float32(e.Lx), float32(e.Ly)
	v.yaw += (x - v.x) * 0.01
	v.pitch = min(1.55, max(-1.55, v.pitch+(y-v.y)*0.01))
	v.x, v.y = x, y
	v.dirty = true
	v.Invalidate()

	return 1
}

func (v *viewport) Wheel(e *kit.InputEvent) int {
	v.zoom = min(3, max(0.35, v.zoom*float32(math.Exp(float64(e.WheelY)*0.1))))
	v.dirty = true
	v.Invalidate()

	return 1
}

func (v *viewport) Draw(rd *kit.Renderer) {
	r := rd.R
	if r == nil || v.W <= 0 || v.H <= 0 {
		return
	}
	rd.ClipPush(v.X, v.Y, v.W, v.H)
	defer rd.ClipPop()
	if err := v.composite(r); err != nil {
		v.err = err
		if v.stop != nil {
			v.stop()
		}
	}
}

func (v *viewport) Destroy() {
	if v.unregister != nil {
		v.unregister()
		v.unregister = nil
	}
	if v.scene != nil {
		v.target.Device().Retire(v.scene.close)
		v.scene = nil
	}
	if v.target != nil {
		v.target.Close()
		v.target = nil
	}
}

func (v *viewport) spin(on bool) {
	if v.spinning == on {
		return
	}
	v.spinning = on
	v.last = time.Time{}
	if on {
		v.play.SetText("Pause")
		v.RequestFrame(0)
	} else {
		v.play.SetText("Spin")
	}
}

func (v *viewport) composite(r *gpu.Raster) error {
	d := r.Device()
	if v.target != nil && v.target.Device() != d {
		v.Destroy()
	}
	if d == nil {
		return gpu.ErrNoDevice
	}
	w, h := v.W, v.H
	if v.target == nil {
		target, err := d.NewTarget(w, h)
		if err != nil {
			return err
		}
		v.target, v.dirty = target, true
		v.unregister = d.OnClose(v.Destroy)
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

	return r.DrawTarget(float32(v.X), float32(v.Y), float32(w), float32(h), v.target, 1)
}

func (v *viewport) render(ctx gpu.Context) error {
	if v.scene == nil {
		s, err := newScene(ctx)
		if err != nil {
			return err
		}
		v.scene = s
	}

	return v.scene.draw(ctx, v.camera(ctx.Target().Size()))
}
