// SPDX-License-Identifier: GPL-3.0-or-later

// Package fireball renders a procedural flame with adjustable lighting.
package fireball

import (
	_ "embed"
	"image/color"
	"math"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// #region fireball-state

// Fireball owns the flame parameters and animation clock.
type Fireball struct {
	rasm.Base

	message            text.Text
	timer              rasm.Timer
	last               time.Time
	elapsed            time.Duration
	speed, heightScale float64
	brightness, hue    float64
}

//go:embed fireball.frag
var fireShader string // shared: every fireball compiles the same embedded shader.

// Init prepares the fireball at its final address.
func (f *Fireball) Init() {
	if f.Widget() != nil {
		return
	}

	f.speed, f.heightScale, f.brightness, f.hue = 1, 1, 1, 30
	rasm.InitBase(f)
	f.message.Meta.SetDecorative()
}

// ChildCount reports the number of inline controls.
func (*Fireball) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (f *Fireball) Child(i int) rasm.Widget {
	if i == 0 {
		return &f.message
	}

	return nil
}

// Metadata identifies the flame preview.
func (*Fireball) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "fireball"}
}

// Layout reserves a 320 by 240 pixel preview.
func (f *Fireball) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	if !rd.Probing() && !f.message.Borrowed() {
		w, h := c.Clamp(320, 240)
		pad := rd.LayoutPad()

		rasm.Layout(&f.message, rd, rasm.Tight(max(0, w-2*pad), h))
		rd.Position(&f.message, pad, 0)
	}

	return 320, 240
}

// #endregion fireball-state

// #region fireball-draw

// DrawTree renders the flame or the shader error.
func (f *Fireball) DrawTree(rd *rasm.Renderer) {
	rect := rasm.NodeRect(f)
	if !rd.ClipVisible(rect) {
		return
	}

	err := rd.Shader(rect, fireShader, gpu.Uniforms{
		"uTime":       f.elapsed.Seconds(),
		"uHeight":     f.heightScale - 1,
		"uBrightness": f.brightness - 1,
		"uHue":        (f.hue - 30) / 360,
	}, f.shade)
	if err != nil {
		f.stopTimer()
		f.message.Paint(rd, rasm.NodeRect(&f.message), err.Error(), color.NRGBA{255, 160, 120, 255}, rasm.AlignLeft, 0)
	}
}

// #endregion fireball-draw

// #region fireball-controls

// Controls builds an inspector bound to the flame.
func (f *Fireball) Controls() *column.Column {
	control := func(label string, value *float64, low, high float64) *slider.Slider {
		return rasm.Init(&slider.Slider{
			Label:      text.Text{String: label},
			Value:      *value,
			Vmin:       low,
			HasMin:     true,
			Vmax:       high,
			HasMax:     true,
			Defval:     *value,
			DefaultSet: true,
			Precision:  2,
			OnChange: func(v float64) {
				*value = v

				f.RequestFrame(0)
				f.Invalidate()
			},
		})
	}
	hue := control("Hue", &f.hue, 0, 360)
	preset := func(name string, degrees float64) *button.Button {
		return rasm.Init(&button.Button{String: name, OnClick: func() { hue.SetValue(degrees) }})
	}

	return rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&panel.Panel{
				Title:   text.Text{String: "Flame"},
				Content: []rasm.Widget{control("Height", &f.heightScale, .25, 1.4), control("Speed", &f.speed, 0, 2)},
			}),
			rasm.Init(&panel.Panel{
				Title: text.Text{String: "Light"},
				Content: []rasm.Widget{
					control("Brightness", &f.brightness, .15, 2),
					hue,
					rasm.Init(
						&row.Row{
							Content: []rasm.Widget{preset("Amber", 30), preset("Blue", 215), preset("Green", 120)},
						},
					),
				},
			}),
		},
	})
}

// #endregion fireball-controls

// #region fireball-schedule

// Frame schedules one animation tick while the preview is running.
func (f *Fireball) Frame() {
	if f.speed == 0 {
		f.stopTimer()

		return
	}

	ctx := f.Ctx()
	if ctx != nil && f.timer == nil && ctx.Host.CanSchedule() {
		if f.last.IsZero() {
			f.last = ctx.Now()
		}

		f.timer = ctx.Host.After(16*time.Millisecond, f.tick)
	}
}

// #endregion fireball-schedule

// #region fireball-free

// Destroy stops the pending animation timer.
func (f *Fireball) Destroy() {
	f.stopTimer()
}

func (f *Fireball) stopTimer() {
	f.last = time.Time{}
	if f.timer != nil {
		f.timer.Stop()

		f.timer = nil
	}
}

// #endregion fireball-free

// #region fireball-frame

func (f *Fireball) tick() {
	if f.timer == nil {
		return
	}

	f.timer = nil
	if f.speed == 0 {
		f.last = time.Time{}

		return
	}

	now := f.Ctx().Now()

	f.elapsed += time.Duration(float64(now.Sub(f.last)) * f.speed)

	f.last = now
	f.RequestFrame(0)
	f.Invalidate()
}

// #endregion fireball-frame

func (f *Fireball) shade(dst []byte, width, height int) {
	seconds := f.elapsed.Seconds()

	if width <= 0 || height <= 0 || len(dst) < width*height*4 {
		return
	}

	minDim := float64(min(width, height))
	radius := minDim * 0.22
	cx, cy := float64(width)*0.5, float64(height)*0.66
	flowTime := seconds * 0.68
	fineTime := seconds * 1.35

	for y := range height {
		py := float64(y) + 0.5
		if py < cy {
			py = cy + (py-cy)/f.heightScale
		}

		for x := range width {
			px := float64(x) + 0.5
			dx := (px - cx) / radius
			dy := (py - cy) / radius

			if math.Abs(dx) > 1.55 || dy < -2.75 || dy > 1.45 {
				i := (y*width + x) * 4

				dst[i], dst[i+1], dst[i+2], dst[i+3] = 0, 0, 0, 255

				continue
			}

			red, green, blue := fireColor(px, py, dx, dy, radius, seconds, flowTime, fineTime)

			i := (y*width + x) * 4

			if f.hue != 30 {
				red, green, blue = shiftFireballColor(red, green, blue, (f.hue-30)/360)
			}

			dst[i] = byte(clamp255(red * f.brightness))
			dst[i+1] = byte(clamp255(green * f.brightness))
			dst[i+2] = byte(clamp255(blue * f.brightness))
			dst[i+3] = 255
		}
	}
}
