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
		rasm.Arrange(n, 10, 20, 200, 200, rasm.NewRenderer())

		return n
	}

	t.Run("Circle", func(t *testing.T) {
		area := control(hsvcontrol.Circle)
		cx, cy, r := float32(area.X+area.W/2), float32(area.Y+area.H/2), float32(area.W/2-1)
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
		a.Press(&input.Event{X: a.X + 1, Y: a.Y + 1})
		require.InDelta(t, 0, a.Picker.HSV()[1], 0.02)
		require.InDelta(t, 1, a.Picker.HSV()[2], 0.02)

		a.Drag(&input.Event{X: a.X + a.W - 1, Y: a.Y + a.H - 1})
		require.InDelta(t, 1, a.Picker.HSV()[1], 0.02)
		require.InDelta(t, 0, a.Picker.HSV()[2], 0.02)
	})

	t.Run("HueStrip", func(t *testing.T) {
		hue := control(hsvcontrol.HueStrip)
		hue.Press(&input.Event{X: hue.X + hue.W/2, Y: hue.Y + 2})
		require.InDelta(t, 0.5, hue.Picker.HSV()[0], 0.01)
		hue.Drag(&input.Event{X: hue.X + hue.W + 20, Y: hue.Y + 2})
		require.InDelta(t, 0.9999, hue.Picker.HSV()[0], 1e-6)
	})

	t.Run("ValueStrip", func(t *testing.T) {
		strip := control(hsvcontrol.ValueStrip)
		strip.Press(&input.Event{X: strip.X + strip.W/2, Y: strip.Y + 1})
		require.InDelta(t, 1, strip.Picker.HSV()[2], 0.02)
		strip.Drag(&input.Event{X: strip.X + strip.W/2, Y: strip.Y + strip.H - 1})
		require.InDelta(t, 0, strip.Picker.HSV()[2], 0.02)
	})
}
