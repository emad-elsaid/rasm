//go:build darwin && !ios && integration

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func dashboard(s gpu.Sink) {
	s.BeginFrame(1920, 1080)
	s.ClearRect(0, 0, 1920, 1080, [4]float32{0.1, 0.1, 0.1, 1})
	s.Font("", 0)

	for i := range 240 {
		x, y := float32(10+i%8*240), float32(8+i/8*36)
		s.ClearRect(int(x), int(y), 220, 28, [4]float32{0.25, 0.3, 0.35, 1})
		s.Text(x+10, y+19, "Material properties", 14, [4]float32{1, 1, 1, 1})
	}

	_ = s.EndFrame()
}

func BenchmarkBackend_Sink(b *testing.B) {
	b.Run("software", func(b *testing.B) {
		s := gpu.NewSoftwareBackend(gpu.NewRaster(1920, 1080)).Sink()
		dashboard(s)

		for b.Loop() {
			dashboard(s)
		}
	})
	b.Run("metal", func(b *testing.B) {
		back, err := New()
		require.NoError(b, err)

		defer back.Close()

		s := back.Sink()
		dashboard(s)
		require.NoError(b, back.Err())

		for b.Loop() {
			dashboard(s)
		}

		require.NoError(b, back.Err())
	})
}
