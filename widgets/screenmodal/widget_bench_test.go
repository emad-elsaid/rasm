// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodal

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&ScreenModal{Host: &placement{}})
	})
	b.Run("input", func(b *testing.B) {
		w := rasm.Init(&ScreenModal{Host: &placement{}})
		defer w.Free()

		e := &input.Event{X: 10, Y: 10}
		for b.Loop() {
			w.PointerMove(e)
		}
	})
}
