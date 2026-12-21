//go:build linux && !js && live

// SPDX-License-Identifier: GPL-3.0-or-later
package vulkan

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
)

func bigScene(s gpu.Sink) {
	s.BeginFrame(1920, 1080)
	s.ClearRect(0, 0, 1920, 1080, [4]float32{0.1, 0.1, 0.1, 1})

	c := [4]float32{0.2, 0.5, 0.9, 1}

	for i := range 200 {
		x, y := float32(i%20*90), float32(i/20*100)
		s.Triangles([][2]float32{{x, y}, {x + 80, y}, {x, y + 90}}, [][4]float32{c, c, c})
	}

	s.Text(20, 40, "The quick brown fox jumps over the lazy dog", 18, [4]float32{1, 1, 1, 1})

	_ = s.EndFrame()
}

func BenchmarkReadbackFrame(bn *testing.B) {
	b := dmabufBackend(bn)
	px := make([]uint32, 1920*1080)

	bigScene(b.Sink())
	bn.ResetTimer()

	for range bn.N {
		bigScene(b.Sink())

		if err := b.ReadFrame(px); err != nil {
			bn.Fatal(err)
		}
	}
}

func BenchmarkDmabufFrame(bn *testing.B) {
	b := dmabufBackend(bn)

	imgs, err := b.NewDmabufImages(1920, 1080, 2, DRMFormatARGB8888, b.DmabufFormats()[0].Modifiers)
	if err != nil {
		bn.Fatal(err)
	}
	defer freePlanes(imgs)

	bn.ResetTimer()

	for i := range bn.N {
		if err := b.UseDmabufImage(i % 2); err != nil {
			bn.Fatal(err)
		}

		bigScene(b.Sink())

		if err := b.Err(); err != nil {
			bn.Fatal(err)
		}
	}
}
