// SPDX-License-Identifier: GPL-3.0-or-later

package hsvcontrol_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/hsvcontrol"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	picker := rasm.Init(
		&colorpicker.ColorPicker{
			Swatch: rasm.Init(&swatch.Swatch{Label: text.Text{String: "Color"}, Color: colors.Color{0.2, 0.5, 0.8, 1}}),
		},
	)

	measure := func(b *testing.B, mode hsvcontrol.Mode) {
		b.Helper()

		coretest.MeasureWidget(b, func() rasm.Widget {
			return rasm.Init(&hsvcontrol.HSVControl{Picker: picker, Mode: mode})
		})
	}

	// Use the most expensive field for the package paint budget.
	measure(b, hsvcontrol.Square)
	b.Run("Circle", func(b *testing.B) { measure(b, hsvcontrol.Circle) })
	b.Run("HueStrip", func(b *testing.B) { measure(b, hsvcontrol.HueStrip) })
	b.Run("ValueStrip", func(b *testing.B) { measure(b, hsvcontrol.ValueStrip) })
}
