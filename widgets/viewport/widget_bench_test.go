// SPDX-License-Identifier: GPL-3.0-or-later

package viewport

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return New(Opt{Fallback: func(rd *rasm.Renderer, r image.Rectangle, _ error) {
			rasm.DrawText(rd, r, "Preview", rd.Theme.Text, rasm.AlignCenter, false)
		}})
	})
}
