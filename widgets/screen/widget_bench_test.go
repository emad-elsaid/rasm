// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"image"
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Screen{
			Areas: []*area.Area{
				rasm.Init(&area.Area{EditorName: "Scene", Body: rasm.Init(&text.Text{String: "Scene"})}),
			},
		})
	})
}

func BenchmarkSavedLayout_Overlaps(b *testing.B) {
	run := func(name string, want bool, rects ...image.Rectangle) {
		b.Run(name, func(b *testing.B) {
			var layout savedLayout

			for _, r := range rects {
				i := len(layout.vertices)

				layout.vertices = append(layout.vertices,
					r.Min, image.Pt(r.Min.X, r.Max.Y), r.Max, image.Pt(r.Max.X, r.Min.Y))
				layout.areas = append(layout.areas, savedArea{vertices: [4]int{i, i + 1, i + 2, i + 3}})
			}

			require.Equal(b, want, layout.overlaps())
			b.ReportAllocs()

			for b.Loop() {
				layout.overlaps()
			}
		})
	}

	run("single", false, image.Rect(0, 0, 1440, 900))
	run("workspace", false,
		image.Rect(0, 0, 1120, 720), image.Rect(0, 720, 1120, 900),
		image.Rect(1120, 0, 1440, 300), image.Rect(1120, 300, 1440, 900))

	for _, n := range []int{100, 1000, 10000} {
		rows, columns := make([]image.Rectangle, n), make([]image.Rectangle, n)
		for i := range n {
			rows[i] = image.Rect(0, i, 1440, i+1)
			columns[i] = image.Rect(i, 0, i+1, 900)
		}

		size := "/" + strconv.Itoa(n)
		run("rows"+size, false, rows...)
		run("columns"+size, false, columns...)

		rows[0].Max.Y++
		run("early"+size, true, rows...)

		rows[0].Max.Y--

		rows[n-2].Max.Y++
		run("late"+size, true, rows...)
	}
}
