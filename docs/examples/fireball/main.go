// SPDX-License-Identifier: GPL-3.0-or-later

// Command fireball animates a fire shader with a software fallback.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"

	_ "embed"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// #region fireball-state

//go:embed fireball.frag
var fireShader string

type fireball struct {
	kit.Base
	timer              kit.Timer
	last, seconds      float64
	speed, heightScale float64
	brightness, hue    float64
}

func newFireball() *fireball {
	f := &fireball{
		speed:       1,
		heightScale: 1,
		brightness:  1,
		hue:         30,
	}
	kit.InitBase(f)

	return f
}

func (*fireball) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "fireball"}
}

func (*fireball) Measure(*kit.Renderer) (int, int) {
	return 320, 240
}

// #endregion fireball-state

// #region fireball-draw
func (f *fireball) Draw(rd *kit.Renderer) {
	if f.W <= 0 || f.H <= 0 {
		return
	}
	rect := kit.NodeRect(f)
	err := rd.Shader(rect, fireShader, gpu.Uniforms{
		"uTime":       f.seconds,
		"uHeight":     f.heightScale - 1,
		"uBrightness": f.brightness - 1,
		"uHue":        (f.hue - 30) / 360,
	}, f.shade)
	if err != nil {
		rd.TextIn(rect, err.Error(), [4]uint8{255, 160, 120, 255}, 0, false)

		return
	}
	if f.speed == 0 {
		f.last = 0

		return
	}
	ctx := f.Ctx()
	if ctx != nil && f.timer == nil && ctx.Host.CanSchedule() {
		if f.last == 0 {
			f.last = kit.NowSeconds()
		}
		f.timer = ctx.Host.After(16, f.tick)
	}
}

// #endregion fireball-draw

// #region fireball-free
func (f *fireball) Destroy() {
	if f.timer != nil {
		f.timer.Stop()
		f.timer = nil
	}
}

// #endregion fireball-free

// #region fireball-frame
func (f *fireball) tick() {
	if f.timer == nil {
		return
	}
	f.timer = nil
	if f.speed == 0 {
		return
	}
	now := kit.NowSeconds()
	f.seconds += (now - f.last) * f.speed
	f.last = now
	f.Invalidate()
}

// #endregion fireball-frame

// #region fireball-controls
func (f *fireball) controls() *kit.Column {
	slider := func(label string, value *float64, low, high float64) *number.Slider {
		return number.NewNumberSlider(label, *value, number.NumberOpts{
			Min:       &low,
			Max:       &high,
			Default:   new(*value),
			Precision: new(2),
			OnChange: func(v float64) {
				*value = v
				f.Invalidate()
			},
		})
	}
	hue := slider("Hue", &f.hue, 0, 360)
	preset := func(name string, degrees float64) *controls.Button {
		return controls.NewButton(name, controls.ButtonOpts{
			OnClick: func() { hue.SetValue(degrees) },
		})
	}

	return kit.NewColumn(
		panel.NewPanel("Flame",
			slider("Height", &f.heightScale, .25, 1.4),
			slider("Speed", &f.speed, 0, 2),
		),
		panel.NewPanel("Light",
			slider("Brightness", &f.brightness, .15, 2),
			hue,
			kit.NewRow(
				preset("Amber", 30),
				preset("Blue", 215),
				preset("Green", 120),
			),
		),
	)
}

// #endregion fireball-controls

// #region fireball
func main() {
	fire := newFireball()
	root := kit.NewSplitWith(fire, fire.controls(), kit.SplitOpts{
		Factor: new(.64),
	})
	root.SetFill(true)
	example.Run(app.NewAppWith(
		"fireball", [2]int{720, 420}, app.AppOpts{
			Padding: new(0),
			Spacing: new(0),
		}, root,
	))
}

// #endregion fireball
