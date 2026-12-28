// SPDX-License-Identifier: GPL-3.0-or-later

package zoomview

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/image"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		w := rasm.Init(&image.Image{})
		w.SetImage([]byte{20, 60, 200, 255, 200, 40, 20, 255}, 2, 1)

		return rasm.Init(&ZoomView{Content: w})
	})
}
