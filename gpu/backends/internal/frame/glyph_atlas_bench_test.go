// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"strconv"
	"testing"
)

func BenchmarkGlyphAtlas_DrawGlyphs(b *testing.B) {
	for _, count := range []int{32, 600} {
		b.Run("labels="+strconv.Itoa(count), func(b *testing.B) {
			batch := &Builder{}
			atlas := NewGlyphAtlas(DefaultAtlasSize)
			atlas.Stale(batch.TextResources())

			labels := make([]string, count)
			for i := range labels {
				labels[i] = "Order #" + strconv.Itoa(10000+i)
			}

			slot := func(i int, _ *AtlasPage) int { return i }

			b.ReportAllocs()

			for b.Loop() {
				batch.Begin(1280, 800)

				for _, label := range labels {
					if !atlas.DrawGlyphs(batch, 10, 28, label, 16, [4]float32{1, 1, 1, 1}, slot) {
						b.Fatal("unexpected glyph fallback")
					}
				}
			}
		})
	}
}
