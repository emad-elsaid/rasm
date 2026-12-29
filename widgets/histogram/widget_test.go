// SPDX-License-Identifier: GPL-3.0-or-later

package histogram

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestSet(t *testing.T) {
	h := rasm.Init(&Histogram{})
	require.NotNil(t, h)
	require.Equal(t, "histogram", h.Type())

	Set(h, []float32{0, 1, 0.5}, 3, 1)

	require.Equal(t, 1, h.Channels)
	require.Equal(t, []float64{0, 1, 0.5}, h.Bins)

	// channels clamp to 1..3
	Set(h, []float32{0, 1, 0.5}, 3, 0)
	require.Equal(t, 1, h.Channels)
	Set(h, []float32{0, 1, 0.5}, 3, 5)
	require.Equal(t, 3, h.Channels)
	require.Equal(t, []float64{0, 1, 0.5, 0, 0, 0, 0, 0, 0}, h.Bins)

	// a single bin still allocates one slot
	Set(h, []float32{0.25}, 1, 1)
	require.Equal(t, []float64{0.25}, h.Bins)
}

func TestHistogram_Draw(t *testing.T) {
	t.Run("live bins and channel count", func(t *testing.T) {
		bins := []float64{0, 0, 0}
		h := rasm.Init(&Histogram{Bins: bins})

		bins[1] = 1

		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 200, 100)
		rasm.Arrange(h, 0, 0, 200, 100, rd)
		h.Draw(rd)
		require.Greater(t, lum(r, 100, 4), lum(r, 4, 4)+30)

		h.Bins = []float64{1, 0, 0, 0, 0, 1}
		h.Channels = 3
		h.Draw(rd)

		left, right := pixel(r, 4, 8), pixel(r, 195, 8)
		require.Greater(t, left>>16&255, left&255+20)
		require.Greater(t, right&255, right>>16&255+20)
	})

	t.Run("HistogramDraw", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 240, 140)
		h := rasm.Init(&Histogram{})

		h.X, h.Y, h.W, h.H = 10, 10, 200, 100
		Set(h, []float32{0, 1, 0.5}, 3, 1)
		h.Draw(rd)

		// The middle bin peaks above the left segment.
		peak := lum(r, 110, 13)
		backTop := lum(r, 14, 13)

		require.Greater(t, peak, 100)
		require.Less(t, backTop, 110)
		require.Greater(t, peak, backTop+50)

		// three channels tint the left/middle/right peaks
		r3 := coretest.Frame(rd, 240, 140)
		h3 := rasm.Init(&Histogram{})

		h3.X, h3.Y, h3.W, h3.H = 10, 10, 200, 100
		Set(h3, []float32{
			1, 0, 0,
			0, 1, 0,
			0, 0, 1,
		}, 3, 3)
		h3.Draw(rd)

		leftPeak := pixel(r3, 14, 16)
		rightPeak := pixel(r3, 205, 20)

		require.Greater(t, int((leftPeak>>16)&0xff), int(leftPeak&0xff)+20)
		require.Greater(t, int(rightPeak&0xff), int((rightPeak>>16)&0xff)+20)
	})

	t.Run("HistogramMappingAndDraw", func(t *testing.T) {
		h := rasm.Init(&Histogram{Bins: []float64{0, 1, 0}, HeightUnits: 4.0})
		require.Equal(t, "histogram", h.Type())
		require.InDelta(t, 4, h.HeightUnits, 1e-6)

		root := rasm.Init(&column.Column{Padding: 4, Content: []rasm.Widget{h}})
		ctx := coretest.Bind(root)
		ctx.Configure(200, 120)

		raster := gpu.NewRaster(200, 120)
		_, drawErr := ctx.Render(raster, 200, 120, true)
		require.NoError(t, drawErr)
		require.NotZero(t, h.W)
		require.NotZero(t, h.H)

		idx := func(x, y int) uint32 { return raster.Pixels()[y*raster.Width()+x] }

		peak := pixelLum(idx(h.X+h.W/2, h.Y+2))
		back := pixelLum(idx(h.X+2, h.Y+2))
		require.Greater(t, peak, back+30, "the middle bin is the histogram peak")

		// three interleaved channels tint the peaks
		rgb := rasm.Init(&Histogram{
			Bins: []float64{
				1, 0, 0,
				0, 1, 0,
				0, 0, 1,
			},
			HeightUnits: 4.0,
			Channels:    3,
		})
		root2 := rasm.Init(&column.Column{Padding: 4, Content: []rasm.Widget{rgb}})
		ctx2 := coretest.Bind(root2)
		ctx2.Configure(200, 120)

		raster2 := gpu.NewRaster(200, 120)

		_, drawErr = ctx2.Render(raster2, 200, 120, true)
		require.NoError(t, drawErr)

		idx2 := func(x, y int) uint32 { return raster2.Pixels()[y*raster2.Width()+x] }
		red := idx2(rgb.X+3, rgb.Y+8)

		blue := idx2(rgb.X+rgb.W-4, rgb.Y+8)

		require.Greater(t, int((red>>16)&0xff), int(red&0xff)+20)
		require.Greater(t, int(blue&0xff), int((blue>>16)&0xff)+20)

		bins := []float64{0, 1, 0}
		SetHistogramBins(h, bins, 5)
		clear(bins)
		require.Equal(t, []float64{0, 1, 0}, h.Bins)
		require.Equal(t, 3, h.Channels)
	})
}

func TestHistogram_LayoutWidget(t *testing.T) {
	rd := rasm.NewRenderer()
	u := rd.Unit()
	hist := rasm.Init(&Histogram{})
	require.Equal(t, a11y.RoleImage, hist.Meta.A11yRole)

	w, h := rasm.Natural(hist, rd)
	require.InDelta(t, 6*u, w, 0)
	require.InDelta(t, 5*u, h, 0)

	hist.HeightUnits = 7
	_, h = hist.LayoutWidget(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	require.InDelta(t, 7*u, h, 0)

	hist.HeightUnits = 0
	_, h = hist.LayoutWidget(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	require.InDelta(t, 5*u, h, 0)
}

func pixelLum(p uint32) int {
	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func lum(r *gpu.Raster, x, y int) int {
	p := pixel(r, x, y)

	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
