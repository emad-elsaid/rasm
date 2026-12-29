// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func BenchmarkContext_ScrollViewport(b *testing.B) {
	for _, count := range []int{30, 300, 3000} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			root, rows := newViewportTable(count)
			ctx := coretest.Bind(root)
			b.Cleanup(ctx.Free)

			r := gpu.NewRaster(320, 180)
			_, err := ctx.Render(r, 320, 180, true)
			require.NoError(b, err)

			for _, row := range rows {
				row.measures, row.arranges = 0, 0
			}

			b.ReportAllocs()

			dy := float32(-10)
			for b.Loop() {
				ctx.ScrollPx(10, 70, 0, dy, 0)
				ctx.Layout()

				dy = -dy
			}

			var measured, arranged int

			for _, row := range rows {
				measured += row.measures
				arranged += row.arranges
			}

			require.Equal(b, -10*(b.N%2), root.Box().Y)
			b.ReportMetric(float64(measured)/float64(b.N), "row-measures/op")
			b.ReportMetric(float64(arranged)/float64(b.N), "row-arranges/op")
		})
	}
}
