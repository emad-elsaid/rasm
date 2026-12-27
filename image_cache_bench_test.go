// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
)

func BenchmarkImageCache_Tick(b *testing.B) {
	for _, paths := range []int{0, 1000, 50000} {
		b.Run(strconv.Itoa(paths), func(b *testing.B) {
			cache := NewImageCache()
			ctx := &Context{images: cache}
			imageNoteWaiter(ctx, "visible", Pixels(0, 0, 4, 4), gpu.PixmapKey{})

			retired := &Context{images: cache}

			for i := range paths {
				path := "missing/" + strconv.Itoa(i)
				cache.Info(path)
				imageNoteWaiter(retired, path, Pixels(0, 0, 4, 4), gpu.PixmapKey{})
			}

			retired.SetImageCache(nil)

			b.Run("Tick", func(b *testing.B) {
				for b.Loop() {
					cache.Tick()
				}
			})
			b.Run("Deadline", func(b *testing.B) {
				for b.Loop() {
					imageNextDue(ctx)
				}
			})
			b.Run("EightRegions", func(b *testing.B) {
				for b.Loop() {
					for i := range 8 {
						imagePassBegin(ctx, Pixels(4+i*8, 0, 4, 4)).endPass()
					}
				}
			})
			b.Run("ReplaceWaiter", func(b *testing.B) {
				rect := Pixels(0, 0, 4, 4)
				for b.Loop() {
					pass := imagePassBegin(ctx, rect)
					imageNoteWaiter(ctx, "visible", rect, gpu.PixmapKey{})
					pass.endPass()
				}
			})
		})
	}
}
