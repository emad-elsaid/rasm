// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewSoftwareBackend(t *testing.T) {
	pm := &Pixmap{W: 4, H: 4, Format: PixmapARGB, PX: make([]uint32, 16)}
	for i := range pm.PX {
		pm.PX[i] = 0xFFFFFFFF
	}

	pm.PX[5] = 0x80204080

	draw := func(r *Raster) {
		r.BeginFrame(80, 80)
		r.DrawImage(3.5, 4.25, 40.5, 33.75, pm, nil, 0.8, 0)
		r.DrawImage(50, 50, 20, 20, pm, nil, 1, ImageNearest)
		require.NoError(t, r.EndFrame())
	}

	cpu := NewRaster(80, 80)
	draw(cpu)

	src := NewRaster(80, 80)
	dst := NewRaster(80, 80)
	ss := NewSoftwareBackend(dst)
	src.AttachSink(ss.Sink())
	draw(src)
	src.DetachSink()

	require.Equal(t, cpu.Pixels(), dst.Pixels())
}

func TestSoftwareBackend_Sink(t *testing.T) {
	t.Run("clear preserves adjacent pixels and respects scissor", func(t *testing.T) {
		r := NewRaster(65, 32)
		s := NewSoftwareBackend(r).Sink()
		s.BeginFrame(65, 32)
		s.ClearRect(0, 0, 65, 32, [4]float32{0, 0, 1, 1})
		s.ClearRect(3, 5, 24, 19, [4]float32{1, 0, 0, 1})
		s.Scissor(4, 6, 2, 2)
		s.ClearRect(0, 0, 9, 9, [4]float32{0, 1, 0, 1})

		require.NoError(t, s.EndFrame())
		require.Equal(t, uint32(0xff), px(r, 27, 5))
		require.Equal(t, uint32(0xff0000), px(r, 26, 5))
		require.Equal(t, uint32(0xff0000), px(r, 3, 6))
		require.Equal(t, uint32(0xff00), px(r, 4, 6))
	})
	t.Run("SoftwareBackendEndFrame", func(t *testing.T) {
		src := NewRaster(32, 24)
		dst := NewRaster(32, 24)
		ss := NewSoftwareBackend(dst)
		src.AttachSink(ss.Sink())
		src.BeginFrame(32, 24)
		src.FillRect(2, 2, 10, 10, [4]float32{1, 0, 0, 1})
		require.NoError(t, src.EndFrame())
		src.DetachSink()
		require.NotEmpty(t, dst.Damage())
	})

	t.Run("SinkDamageHonorsFullFrame", func(t *testing.T) {
		dst := NewRaster(40, 30)

		var regions int

		ss := NewSoftwareBackend(dst)

		sink, ok := ss.Sink().(*FuncSink)
		require.True(t, ok)

		sink.EndFrameFunc = func() error {
			regions++

			return nil
		}

		src := NewRaster(40, 30)
		src.AttachSink(ss.Sink())
		src.BeginFrame(40, 30)
		src.SetAlpha(true)
		src.Clear(0, 0, 40, 30)
		require.NoError(t, src.EndFrameRegion(5, 5, 10, 10)) // fullDamage from SetAlpha: must report the full frame

		d := src.Damage()
		require.Len(t, d, 1)
		require.Equal(t, [4]int{0, 0, 40, 30}, d[0])
		require.Equal(t, 1, regions)
		src.DetachSink()
	})

	t.Run("SinkEmptyRegionReportsFullFrame", func(t *testing.T) {
		dst := NewRaster(20, 10)
		ss := NewSoftwareBackend(dst)
		src := NewRaster(20, 10)
		src.AttachSink(ss.Sink())
		src.BeginFrame(20, 10)
		require.NoError(t, src.EndFrameRegion(3, 3, 0, 5)) // An empty region reports the full frame.

		d := src.Damage()
		require.Len(t, d, 1)
		require.Equal(t, [4]int{0, 0, 20, 10}, d[0])
		src.DetachSink()
	})
}
