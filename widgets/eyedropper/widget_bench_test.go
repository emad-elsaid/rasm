// SPDX-License-Identifier: GPL-3.0-or-later

package eyedropper

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Eyedropper{})
	})
	b.Run("input", func(b *testing.B) {
		w := rasm.Init(&Eyedropper{})
		ctx := coretest.Bind(w)

		defer ctx.Free()
		defer ctx.Root().Free()

		frame := gpu.NewRaster(256, 192)
		if _, err := ctx.Render(frame, 256, 192, true); err != nil {
			b.Fatal(err)
		}

		e := &input.Event{X: 10, Y: 10}
		for b.Loop() {
			w.Press(e)
		}
	})
}
