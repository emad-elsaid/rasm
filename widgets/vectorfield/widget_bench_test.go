// SPDX-License-Identifier: GPL-3.0-or-later

package vectorfield

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return New("XYZ", []float64{1, 2, 3}, Opt{})
	})
}
