// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "testing"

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
