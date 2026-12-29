// SPDX-License-Identifier: GPL-3.0-or-later

package waveform_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/emad-elsaid/rasm/widgets/waveform"
	"github.com/stretchr/testify/require"
)

func TestWaveform_Init(t *testing.T) {
	t.Run("drag to the right edge reaches the clip end", func(t *testing.T) {
		w := rasm.Init(&waveform.Waveform{})

		s := coretest.New(w, 100, 40)
		defer s.Close()

		s.Frame()
		s.Press(99, 20, 0)
		require.InDelta(t, 0.99, w.Cursor(), 1e-12)
		s.Release(100, 20, 0)
		require.InDelta(t, 1, w.Cursor(), 0)
		require.Equal(t, uint32(0xffc863), s.Frame().Pixels()[99])
	})
	t.Run("timeline and waveform playheads share a pixel while scrubbing", func(t *testing.T) {
		var line *timeline.Timeline

		w := rasm.Init(&waveform.Waveform{
			OnSeek: func(f float64) {
				line.SetCursor(8 + 100*f)
			},
		})

		line = rasm.Init(&timeline.Timeline{
			OnSeek: func(at float64) {
				w.SetCursor((at - 8) / 100)
			},
		})
		line.SetView(0, 120)
		line.SetEvents([]timeline.Event{{Start: 8, Duration: 100, Child: w}})

		s := coretest.New(line, 401, 100)
		defer s.Close()

		s.Frame()

		for _, y := range []int{5, w.Box().Y + 1} {
			s.Press(40, y, 0)

			white := s.Frame().Pixels()[40]

			s.Motion(330, y, 0)
			s.Release(330, y, 0)

			pixels := s.Frame().Pixels()
			require.Equal(t, white, pixels[330])
			require.Equal(t, uint32(0xffc863), pixels[(w.Box().Y+1)*401+330])
		}
	})
	t.Run("asymmetric peaks survive downsampling and source reuse", func(t *testing.T) {
		samples := make([]float32, 1000)

		samples[131], samples[138], samples[279] = 2, -0.5, -1

		w := rasm.Init(&waveform.Waveform{Samples: samples, Color: color.NRGBA{255, 255, 255, 255}})
		require.Nil(t, w.Samples)
		clear(samples)

		rd := rasm.NewRenderer()

		r := gpu.NewRaster(100, 41)
		rd.BeginFrame(r, 100, 41)
		rd.ClipReset(100, 41)
		rasm.Layout(w, rd, rasm.Tight(100, 41)).At(rd, 0, 0)

		rd.Bounds = w.Box()
		w.Draw(rd)

		at := func(x, y int) uint32 {
			return r.Pixels()[100*y+x]
		}
		for _, y := range []int{0, 15, 30} {
			require.Equal(t, uint32(0xffffff), at(13, y))
		}

		require.NotEqual(t, uint32(0xffffff), at(13, 31))
		require.Equal(t, uint32(0xffffff), at(27, 40))
		require.NotEqual(t, uint32(0xffffff), at(27, 19))
		w.SetSamples([]float32{float32(math.NaN())})

		rd.Bounds = w.Box()
		w.Draw(rd)
		require.NotEqual(t, uint32(0xffffff), at(13, 0))
		require.Equal(t, uint32(0xffffff), at(13, 20))

		w.Color = color.NRGBA{}
		rd.Bounds = w.Box()
		w.Draw(rd)
		require.Equal(t, uint32(0x51d0ca), at(13, 20))
	})
	t.Run("scrub zoomed timeline child in clip coordinates", func(t *testing.T) {
		var seeks []float64

		w := rasm.Init(&waveform.Waveform{
			Samples: []float32{-1, 1},
			OnSeek: func(v float64) {
				seeks = append(seeks, v)
			},
		})
		line := rasm.Init(&timeline.Timeline{})
		line.SetEvents([]timeline.Event{{Duration: 1, Child: w}})
		line.SetView(0.25, 0.75)

		ctx := coretest.Bind(line)

		defer ctx.Free()

		r := gpu.NewRaster(401, 100)
		_, drawErr := ctx.Render(r, 401, 100, true)
		require.NoError(t, drawErr)
		w.SetCursor(0.6)
		require.Empty(t, seeks)
		ctx.Press(100, 60, 0)
		require.Len(t, seeks, 1)
		require.InDelta(t, 0.375, seeks[0], 0.002)

		ctx.Motion(250, 60, 0)
		ctx.Release(680, 60, 0)
		require.InDelta(t, 1.0, w.Cursor(), 0)
		require.InDelta(t, 1.0, seeks[len(seeks)-1], 0)
		w.SetCursor(math.NaN())
		require.True(t, math.IsNaN(w.Cursor()))
	})
}
