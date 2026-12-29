// SPDX-License-Identifier: GPL-3.0-or-later

package hsvcontrol_test

import (
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/hsvcontrol"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestHSVControl_Drag(t *testing.T) {
	control := func(mode hsvcontrol.Mode) *hsvcontrol.HSVControl {
		picker := rasm.Init(
			&colorpicker.ColorPicker{Swatch: rasm.Init(&swatch.Swatch{Color: colors.Color{0, 1, 0, 1}})},
		)
		n := rasm.Init(&hsvcontrol.HSVControl{Picker: picker, Mode: mode})
		rd := rasm.NewRenderer()
		rasm.Layout(n, rd, rasm.Tight(200, 200)).At(rd, 10, 20)

		return n
	}

	t.Run("Circle", func(t *testing.T) {
		area := control(hsvcontrol.Circle)
		cx, cy, r := float32(
			area.Box().X+area.Box().W/2,
		), float32(
			area.Box().Y+area.Box().H/2,
		), float32(
			area.Box().W/2-1,
		)
		area.Press(&input.Event{X: int(cx), Y: int(cy + r)})
		require.InDelta(t, 0, area.Picker.HSV()[0], 0.02)
		require.InDelta(t, 1, area.Picker.HSV()[1], 0.02)

		th := -math.Pi / 3 // hue 1/3
		area.Drag(&input.Event{
			X: int(float32(cx) + r*float32(math.Sin(th))),
			Y: int(cy - r*float32(math.Cos(th))),
		})
		require.InDelta(t, 1.0/3, area.Picker.HSV()[0], 0.02)
		require.InDelta(t, 1, area.Picker.HSV()[1], 0.02)

		// Each wheel notch changes the value by 0.05.
		area.Picker.SetHSV(area.Picker.HSV()[0], area.Picker.HSV()[1], 0.5)
		area.Wheel(&input.Event{Delta: 2})
		require.InDelta(t, 0.6, area.Picker.HSV()[2], 1e-5)
	})

	t.Run("Square", func(t *testing.T) {
		a := control(hsvcontrol.Square)
		a.Press(&input.Event{X: a.Box().X + 1, Y: a.Box().Y + 1})
		require.InDelta(t, 0, a.Picker.HSV()[1], 0.02)
		require.InDelta(t, 1, a.Picker.HSV()[2], 0.02)

		a.Drag(&input.Event{X: a.Box().X + a.Box().W - 1, Y: a.Box().Y + a.Box().H - 1})
		require.InDelta(t, 1, a.Picker.HSV()[1], 0.02)
		require.InDelta(t, 0, a.Picker.HSV()[2], 0.02)
	})

	t.Run("HueStrip", func(t *testing.T) {
		hue := control(hsvcontrol.HueStrip)
		hue.Press(&input.Event{X: hue.Box().X + hue.Box().W/2, Y: hue.Box().Y + 2})
		require.InDelta(t, 0.5, hue.Picker.HSV()[0], 0.01)
		hue.Drag(&input.Event{X: hue.Box().X + hue.Box().W + 20, Y: hue.Box().Y + 2})
		require.InDelta(t, 0.9999, hue.Picker.HSV()[0], 1e-6)
	})

	t.Run("ValueStrip", func(t *testing.T) {
		strip := control(hsvcontrol.ValueStrip)
		strip.Press(&input.Event{X: strip.Box().X + strip.Box().W/2, Y: strip.Box().Y + 1})
		require.InDelta(t, 1, strip.Picker.HSV()[2], 0.02)
		strip.Drag(&input.Event{X: strip.Box().X + strip.Box().W/2, Y: strip.Box().Y + strip.Box().H - 1})
		require.InDelta(t, 0, strip.Picker.HSV()[2], 0.02)
	})
}
