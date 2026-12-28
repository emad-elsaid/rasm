// SPDX-License-Identifier: GPL-3.0-or-later

package gizmo

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Gizmo{Value: Transform{}, Mode: Bounds, Size: [3]float64{120, 80}})
	})
}
