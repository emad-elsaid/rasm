// SPDX-License-Identifier: GPL-3.0-or-later

package swatch

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	color := colors.Color{0.2, 0.5, 0.8, 1}

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Swatch{Label: text.Text{String: "Color"}, Color: color})
	})
}
