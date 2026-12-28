// SPDX-License-Identifier: GPL-3.0-or-later

package waveform_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/waveform"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&waveform.Waveform{Samples: []float32{0, 0.2, -0.9, 0.7, -0.3, 0.1, 0}})
	})
}
