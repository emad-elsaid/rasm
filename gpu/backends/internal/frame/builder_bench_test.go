// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
)

func BenchmarkBuilder_Sink(b *testing.B) {
	for _, name := range []string{"Ramp", "Sphere", "Checker", "Alternating"} {
		b.Run(name, func(b *testing.B) {
			var builder Builder

			r := gpu.NewRaster(1024, 768)
			r.AttachSink(builder.Sink())

			left, right := [4]float32{1, 0, 0, 1}, [4]float32{0, 0, 1, 1}
			light := [3]float32{0.4, -0.6, 0.7}
			co := make([][2]float32, 30000)
			col := make([][4]float32, len(co))
			large := true

			for b.Loop() {
				r.BeginFrame(1024, 768)

				switch name {
				case "Ramp":
					for x := range 280 {
						r.Gradient(float32(2*x), 0, 2, 40, left, right, right, left)
					}
				case "Sphere":
					r.Sphere(100, 100, 80, light, [4]float32{0.75, 0.75, 0.75, 1})
				case "Checker":
					r.WidgetBase(&gpu.WidgetBase{
						Rect: [4]float32{0, 0, 140, 20}, Rad: 4, Radi: 3,
						Corners: gpu.CornerAll, Pixelsize: 1, AlphaChecker: true,
					})
				case "Alternating":
					n := 300
					if large {
						n = len(co)
					}

					r.Triangles(co[:n], col[:n])

					large = !large
				}

				_ = r.EndFrame()
			}

			if name != "Alternating" {
				b.ReportMetric(float64(len(builder.Data())/VertexBytes), "vertices/op")
			}
		})
	}
}

func BenchmarkBuilder_RoundedRect(b *testing.B) {
	for _, tc := range []struct {
		name                string
		shader, alternating bool
	}{
		{"Steady/Triangles", false, false},
		{"Steady/Shader", true, false},
		{"Alternating/Triangles", false, true},
		{"Alternating/Shader", true, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var builder Builder

			if tc.shader {
				builder.Sink().RoundedRectFunc = builder.RoundedRect
			}

			r := gpu.NewRaster(1024, 768)
			r.AttachSink(builder.Sink())

			box := gpu.WidgetBase{
				Rad: 6, Radi: 5, Corners: gpu.CornerAll,
				Inner1: [4]float32{1, 0, 0, 1}, Inner2: [4]float32{0, 0, 1, 1},
				Outline: [4]float32{0, 0, 0, 1}, Emboss: [4]float32{1, 1, 1, 0.25},
			}
			draw := func() {
				r.BeginFrame(1024, 768)

				for i := range 400 {
					box.Rect = [4]float32{float32(i%20) * 50, float32(i/20) * 36, 44, 30}
					box.ShadeHorizontal = tc.alternating && i%2 != 0
					r.WidgetBase(&box)
				}

				_ = r.EndFrame()
			}
			draw()

			for b.Loop() {
				draw()
			}

			var vertices, instances int

			for _, d := range builder.Draws() {
				if d.Kind == DrawRounded {
					instances += d.Count
				} else {
					vertices += d.Count
				}
			}

			b.ReportMetric(float64(vertices), "vertices/op")
			b.ReportMetric(float64(instances), "instances/op")
			b.ReportMetric(float64(len(builder.Data())), "upload-B/op")
			b.ReportMetric(float64(len(builder.Draws())), "draws/op")
		})
	}
}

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

				_ = r.EndFrame()

				if len(builder.Data()) == 0 {
					b.Fatal("missing vertices")
				}
			}
		})
	}
}
