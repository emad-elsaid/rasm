// SPDX-License-Identifier: GPL-3.0-or-later

package histogram

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Histogram{Bins: []float64{0.1, 0.3, 0.8, 0.4}})
	})
}
