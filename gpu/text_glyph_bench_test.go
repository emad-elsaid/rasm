// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"runtime"
	"strconv"
	"testing"
)

func BenchmarkTextResources_MeasureText(b *testing.B) {
	fonts := NewTextResources()

	const size = 14

	var labels [256]string

	for i := range labels {
		labels[i] = "Label " + strconv.Itoa(i)
		fonts.MeasureText("", 0, size, labels[i])
	}

	for _, n := range []int{1, 2, len(labels)} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			i := 0
			for b.Loop() {
				fonts.MeasureText("", 0, size, labels[i&(n-1)])

				i++
			}
		})
	}

	b.Run("Parallel256", func(b *testing.B) {
		b.RunParallel(func(pb *testing.PB) {
			i := 0
			for pb.Next() {
				fonts.MeasureText("", 0, size, labels[i%len(labels)])

				i++
			}
		})
	})

	b.Run("Unique", func(b *testing.B) {
		fonts.flushFontCaches()
		fonts.MeasureText("", 0, size, "warmup")

		start := liveTextHeap()

		i := 0
		for b.Loop() {
			fonts.MeasureText("", 0, size, "Record "+strconv.Itoa(i))

			i++
		}

		b.ReportMetric(float64(liveTextHeap()-start)/(1<<20), "MiB-retained")
	})
}

func liveTextHeap() int64 {
	runtime.GC()

	var stats runtime.MemStats

	runtime.ReadMemStats(&stats)

	return int64(stats.HeapAlloc)
}

func BenchmarkTextResources_PrepareText(b *testing.B) {
	fonts := NewTextResources()

	for _, glyphs := range []bool{false, true} {
		b.Run("Glyphs="+strconv.FormatBool(glyphs), func(b *testing.B) {
			fonts.flushFontCaches()

			i := 0
			for b.Loop() {
				run, _ := fonts.PrepareText("", 0, 14, "Record "+strconv.Itoa(i))
				if glyphs {
					run.Glyphs()
				}

				i++
			}
		})
	}
}
