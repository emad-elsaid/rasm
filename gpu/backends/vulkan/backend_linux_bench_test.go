//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func BenchmarkBackend_Sink(b *testing.B) {
	b.Run("SnappedLabels", func(b *testing.B) {
		back, err := New()
		require.NoError(b, err)

		defer back.Close()

		var labels [320]string

		for i := range labels {
			labels[i] = "file_" + strconv.Itoa(i) + ".go"
		}

		s := back.Sink()
		draw := func() {
			s.BeginFrame(1280, 800)
			s.ClearRect(0, 0, 1280, 800, [4]float32{0, 0, 0, 1})
			s.Font("", int(gpu.TextSnap))

			for i, label := range labels {
				s.Text(float32(i%8*160), float32(i/8*20+16), label, 15, [4]float32{1, 1, 1, 1})
			}

			if err := s.EndFrame(); err != nil {
				b.Fatal(err)
			}
		}
		draw()
		b.ResetTimer()

		for range b.N {
			draw()
		}
	})
}
