// SPDX-License-Identifier: GPL-3.0-or-later

package viewport

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		preview := rasm.Init(&text.Text{String: "Preview", Align: rasm.AlignCenter})

		return rasm.Init(&Viewport{
			Fallback: func(rd *rasm.Renderer, r image.Rectangle, _ error) {
				r.Min.X += rd.Pad()

				r.Max.X -= rd.Pad()
				rasm.Layout(preview, rd, rasm.Tight(float32(r.Dx()), float32(r.Dy()))).
					At(rd, float32(r.Min.X), float32(r.Min.Y))
				rasm.DrawTree(preview, rd)
			},
		})
	})
}
