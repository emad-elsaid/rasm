// SPDX-License-Identifier: GPL-3.0-or-later

package vectorscope_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/vectorscope"
)

func BenchmarkWidget(b *testing.B) {
	frame := coretest.SampleFrame()

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&vectorscope.Vectorscope{Input: frame})
	})
}
