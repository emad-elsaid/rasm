// SPDX-License-Identifier: GPL-3.0-or-later

package normal

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return New("Normal", [3]float64{0, 0, 1}, Opt{})
	})
}
