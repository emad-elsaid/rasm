// SPDX-License-Identifier: GPL-3.0-or-later

// Package fireball renders a procedural flame with adjustable lighting.
package fireball

import (
	"time"

	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"

	"github.com/emad-elsaid/bui-go/kit/widgets/panel"

	_ "embed"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// #region fireball-state

//go:embed fireball.frag
var fireShader string

// Fireball owns the flame parameters and animation clock.
type Fireball struct {
	kit.Base
	timer              kit.Timer
	last, elapsed      time.Duration
	speed, heightScale float64
	brightness, hue    float64
}

// New creates a flame at normal speed and brightness.
func New() *Fireball {
	f := &Fireball{
		speed:       1,
		heightScale: 1,
		brightness:  1,
		hue:         30,
	}
	kit.InitBase(f)

	return f
}

// WidgetInfo identifies the flame preview.
func (*Fireball) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "fireball"}
}

// Measure reserves a 320 by 240 pixel preview.
func (*Fireball) Measure(*kit.Renderer) (int, int) {
	return 320, 240
}

// #endregion fireball-state

// #region fireball-draw

// Draw renders the flame and schedules the next frame when running.
func (f *Fireball) Draw(rd *kit.Renderer) {
	if f.W <= 0 || f.H <= 0 {
		return
	}
	rect := kit.NodeRect(f)
	err := rd.Shader(rect, fireShader, gpu.Uniforms{
		"uTime":       f.elapsed.Seconds(),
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
			f.last = kit.Now()
		}
		f.timer = ctx.Host.After(16*time.Millisecond, f.tick)
	}
}

// #endregion fireball-draw

// #region fireball-free

// Destroy stops the pending animation timer.
func (f *Fireball) Destroy() {
	if f.timer != nil {
		f.timer.Stop()
		f.timer = nil
	}
}

// #endregion fireball-free

// #region fireball-controls

// Controls builds an inspector bound to the flame.
func (f *Fireball) Controls() *column.Column {
	control := func(label string, value *float64, low, high float64) *slider.Slider {
		return slider.New(label, *value, slider.Opt{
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
	hue := control("Hue", &f.hue, 0, 360)
	preset := func(name string, degrees float64) *button.Button {
		return button.New(name, button.Opt{
			OnClick: func() { hue.SetValue(degrees) },
		})
	}

	return column.New(
		column.Opt{},
		panel.New("Flame",
			panel.Opt{},
			control("Height", &f.heightScale, .25, 1.4),
			control("Speed", &f.speed, 0, 2),
		),
		panel.New("Light",
			panel.Opt{},
			control("Brightness", &f.brightness, .15, 2),
			hue,
			row.New(
				row.Opt{},
				preset("Amber", 30),
				preset("Blue", 215),
				preset("Green", 120),
			),
		),
	)
}

// #endregion fireball-controls

// #region fireball-frame

func (f *Fireball) tick() {
	if f.timer == nil {
		return
	}
	f.timer = nil
	if f.speed == 0 {
		return
	}
	now := kit.Now()
	f.elapsed += time.Duration(float64(now-f.last) * f.speed)
	f.last = now
	f.Invalidate()
}

// #endregion fireball-frame
