// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
)

func BenchmarkBuilder_Triangles(b *testing.B) {
	b.Run("PackedLists", func(b *testing.B) {
		co := make([][2]float32, 120)
		colors := make([][4]float32, len(co))

		for b.Loop() {
			var builder Builder
			builder.Begin(1024, 768)

			for range 400 {
				builder.Triangles(co, colors)
			}
			if len(builder.Data()) != 400*len(co)*VertexBytes {
				b.Fatal("missing vertices")
			}
		}
	})

	for _, mode := range []string{"Cold", "Steady"} {
		b.Run(mode, func(b *testing.B) {
			r := gpu.NewRaster(1024, 768)
			var builder Builder
			r.AttachSink(builder.Sink())
			color := [4]float32{1, 0.5, 0, 1}

			for b.Loop() {
				if mode == "Cold" {
					builder = Builder{}
					r.AttachSink(builder.Sink())
				}
				r.BeginFrame(1024, 768)

				for i := range 400 {
					r.RoundRect(float32(i%20)*50, float32(i/20)*36, 44, 30, 6, color)
				}
				r.EndFrame()
				if len(builder.Data()) == 0 {
					b.Fatal("missing vertices")
				}
			}
		})
	}
}
