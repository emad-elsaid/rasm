// SPDX-License-Identifier: GPL-3.0-or-later

package image

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		w := rasm.Init(&Image{ImageFit: rasm.FitContain})
		w.SetImage([]byte{20, 60, 200, 255, 200, 40, 20, 255}, 2, 1)

		return w
	})
}
