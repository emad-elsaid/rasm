// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "testing"

func BenchmarkCommandBuffer_Reset(b *testing.B) {
	coords := make([][2]float32, 180)
	colors := make([][4]float32, 180)
	record := func(buffer *CommandBuffer, small bool) error {
		buffer.Reset()
		buffer.BeginFrame(1920, 1080)

		// Match the dashboard's 898 commands and 114,648 vertices without tessellation.
		quads, rounded := 268, 628
		if small {
			quads, rounded = 16, 8
		}

		for range quads {
			buffer.Triangles(coords[:6], colors[:6])
		}

		for range rounded {
			buffer.Triangles(coords, colors)
		}

		return buffer.EndFrame()
	}

	for _, name := range []string{"Small", "DashboardScale", "Alternating"} {
		b.Run(name, func(b *testing.B) {
			buffer := NewCommandBuffer()
			small := name == "Small"

			frame := func() {
				if err := record(buffer, small); err != nil {
					b.Fatal(err)
				}

				if name == "Alternating" {
					small = !small
				}
			}

			for range 4 {
				frame()
			}

			b.ReportAllocs()

			for b.Loop() {
				frame()
			}
		})
	}
}

func BenchmarkCommandBuffer_Replay(b *testing.B) {
	for _, name := range []string{"Images", "Meshes"} {
		b.Run(name, func(b *testing.B) {
			buffer := NewCommandBuffer()
			sink := &FuncSink{}

			for range 16 {
				switch name {
				case "Images":
					img := &Pixmap{W: 256, H: 256, PX: make([]uint32, 256*256)}
					buffer.Image(0, 0, 256, 256, img, nil, 1, 0)
				case "Meshes":
					buffer.Mesh(make([]MeshVertex, 10000), make([]uint32, 15000), &Texture{}, 0, 0, 0)
				}
			}

			for b.Loop() {
				if err := buffer.Replay(sink); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
