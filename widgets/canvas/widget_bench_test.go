// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		w := rasm.Init(&Canvas{})
		w.AddItem(&Item{ID: 1, Type: ItemRect, Coords: []float32{10, 10, 80, 80}, Fill: color.NRGBA{255, 0, 0, 255}})

		return w
	})
}
