// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	source := rasm.Init(&swatch.Swatch{Label: text.Text{String: "Color"}, Color: colors.Color{0.2, 0.5, 0.8, 1}})

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&colorpicker.ColorPicker{Swatch: source})
	})
	b.Run("square", func(b *testing.B) {
		source.SetSquare(true)
		source.SetAlpha(false)
		coretest.MeasureWidget(b, func() rasm.Widget {
			return rasm.Init(&colorpicker.ColorPicker{Swatch: source})
		})
	})
}
