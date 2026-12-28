// SPDX-License-Identifier: GPL-3.0-or-later

package curvemapping

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&CurveMapping{Initial: []CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}})
	})
}
