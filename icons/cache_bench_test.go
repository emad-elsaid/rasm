// SPDX-License-Identifier: GPL-3.0-or-later

package icons

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
)

func paletteTint(i int) [4]float32 {
	return [4]float32{float32(i%256) / 255, float32(i/256) / 255, 0, 1}
}

func BenchmarkCache_Bitmap(b *testing.B) {
	for _, keys := range []int{767, 768, 769} {
		b.Run(fmt.Sprintf("palette/%d", keys), func(b *testing.B) {
			benchmarkCycle(b, keys, keys)
		})
		b.Run(fmt.Sprintf("resize/%d", keys), func(b *testing.B) {
			benchmarkCycle(b, keys, 256)
		})
	}
}

func benchmarkCycle(b *testing.B, keys, colors int) {
	b.Helper()

	var cache Cache

	icon := ObjectData()
	last := make([]*gpu.Pixmap, keys)
	peak := 0
	cycle := func() int {
		rasters := 0

		for i := range keys {
			p := cache.Bitmap(icon, 12+8*(i/colors), paletteTint(i%colors), 0)
			if last[i] != p {
				last[i] = p
				rasters++

				peak = max(peak, cache.bytes)
			}
		}

		return rasters
	}
	cycle()

	rasters := 0
	for b.Loop() {
		rasters += cycle()
	}

	b.ReportMetric(float64(rasters)/float64(b.N), "rasters/op")
	b.ReportMetric(float64(peak), "peak-pixel-B")
}
