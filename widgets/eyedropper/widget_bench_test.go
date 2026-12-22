// SPDX-License-Identifier: GPL-3.0-or-later

package eyedropper

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return New(nil)
	})
	b.Run("input", func(b *testing.B) {
		w := New(nil)
		ctx := coretest.Bind(w)

		defer ctx.Free()
		defer ctx.Root.Free()

		frame := gpu.NewRaster(256, 192)
		if _, err := ctx.Render(frame, 256, 192, true); err != nil {
			b.Fatal(err)
		}

		e := &rasm.InputEvent{X: 10, Y: 10}
		for b.Loop() {
			w.Press(e)
		}
	})
}
