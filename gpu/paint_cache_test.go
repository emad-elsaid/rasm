// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPaintCache_Draw(t *testing.T) {
	red := [4]float32{1, 0, 0, 1}

	t.Run("detach during replay stops the old stream", func(t *testing.T) {
		r := NewRaster(20, 20)
		calls := 0
		s := &FuncSink{BorrowTriangles: true, TrianglesFunc: func(_ [][2]float32, _ [][4]float32) {
			calls++
			if calls == 3 {
				r.DetachSink()
			}
		}}
		r.AttachSink(s)

		var cache PaintCache

		cache.Draw(r, func() {
			r.FillRect(0, 0, 10, 10, red)
			r.FillRect(10, 10, 10, 10, red)
		})
		cache.Draw(r, func() { t.Fatal("unexpected redraw") })
		require.Equal(t, 3, calls)
	})

	t.Run("software requires matching backdrop", func(t *testing.T) {
		r := NewRaster(20, 20)
		calls := 0
		draw := func() {
			calls++

			r.FillRect(0, 0, 20, 20, red)
		}

		var cache PaintCache

		cache.Draw(r, draw)
		r.Clear(0, 0, 20, 20)
		cache.Draw(r, draw)
		require.Equal(t, 1, calls)
		require.Equal(t, uint32(0xff0000), r.Pixels()[0])

		cache.Draw(r, draw)
		require.Equal(t, 2, calls)
	})
	t.Run("native replay owns triangles and respects clip and target", func(t *testing.T) {
		var colors [][4]float32

		s := &FuncSink{BorrowTriangles: true, TrianglesFunc: func(_ [][2]float32, c [][4]float32) {
			colors = append(colors, c[0])
		}}
		r := NewRaster(20, 20)
		r.AttachSink(s)

		var cache PaintCache

		calls := 0
		draw := func() {
			calls++

			r.FillRect(0, 0, 20, 20, red)
		}
		cache.Draw(r, draw)

		green := [4]float32{0, 1, 0, 1}
		r.FillRect(0, 0, 20, 20, green)
		cache.Draw(r, draw)
		require.Equal(t, [][4]float32{red, green, red}, colors)
		require.Equal(t, 1, calls)

		r.SetClip(0, 0, 5, 5)
		cache.Draw(r, draw)
		cache.Draw(r, draw)
		require.Equal(t, 2, calls)

		r.AttachSink(s)
		cache.Draw(r, draw)
		require.Equal(t, 3, calls)
	})
}
