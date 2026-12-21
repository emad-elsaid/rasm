// SPDX-License-Identifier: GPL-3.0-or-later

package histogram

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestSet(t *testing.T) {
	rasm.SetScale(1)

	h := New(nil, Opt{})
	require.NotNil(t, h)
	require.Equal(t, "histogram", h.Type())
	require.InDelta(t, 5, h.HeightUnits, 0)

	Set(h, []float32{0, 1, 0.5}, 3, 1)

	d := h.data
	require.Equal(t, 3, d.n)
	require.Equal(t, 1, d.channels)
	require.Equal(t, []float32{0, 1, 0.5}, d.bins)

	// channels clamp to 1..3
	Set(h, []float32{0, 1, 0.5}, 3, 0)
	require.Equal(t, 1, h.data.channels)
	Set(h, []float32{0, 1, 0.5}, 3, 5)
	require.Equal(t, 3, h.data.channels)

	// a single bin still allocates one slot
	Set(h, []float32{0.25}, 1, 1)
	require.Equal(t, 1, h.data.n)
	require.Len(t, h.data.bins, 1)
}

func TestHistogram_Draw(t *testing.T) {
	t.Run("HistogramDraw", func(t *testing.T) {
		rasm.SetScale(1)

		r := drawRig(240, 140)
		h := New(nil, Opt{})

		h.X, h.Y, h.W, h.H = 10, 10, 200, 100
		Set(h, []float32{0, 1, 0.5}, 3, 1)
		h.Draw(testRD)

		// The middle bin peaks above the left segment.
		peak := lum(r, 110, 13)
		backTop := lum(r, 14, 13)

		require.Greater(t, peak, 100)
		require.Less(t, backTop, 110)
		require.Greater(t, peak, backTop+50)

		// three channels tint the left/middle/right peaks
		r3 := drawRig(240, 140)
		h3 := New(nil, Opt{})

		h3.X, h3.Y, h3.W, h3.H = 10, 10, 200, 100
		Set(h3, []float32{
			1, 0, 0,
			0, 1, 0,
			0, 0, 1,
		}, 3, 3)
		h3.Draw(testRD)

		leftPeak := pixel(r3, 14, 16)
		rightPeak := pixel(r3, 205, 20)

		require.Greater(t, int((leftPeak>>16)&0xff), int(leftPeak&0xff)+20)
		require.Greater(t, int(rightPeak&0xff), int((rightPeak>>16)&0xff)+20)
	})

	t.Run("HistogramMappingAndDraw", func(t *testing.T) {
		h := New([]float64{0, 1, 0}, Opt{Height: new(4.0)})
		require.Equal(t, "histogram", h.Type())
		require.InDelta(t, 4, h.HeightUnits, 1e-6)

		root := column.New(column.Opt{Padding: 4}, h)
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
		rgb := New([]float64{
			1, 0, 0,
			0, 1, 0,
			0, 0, 1,
		}, Opt{Height: new(4.0), Channels: 3})
		root2 := column.New(column.Opt{Padding: 4}, rgb)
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

		SetHistogramBins(h, []float64{0, 0, 0}, 1)
		SetHistogramBins(h, []float64{0, 1, 0}, 5)
	})
}

func pixelLum(p uint32) int {
	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func TestHistogram_Measure(t *testing.T) {
	rasm.SetScale(1)

	u := testRD.Unit()
	hist := New(nil, Opt{})
	require.Equal(t, rasm.RoleImage, hist.Meta.A11yRole)

	w, h := rasm.Natural(hist, testRD)
	require.Equal(t, 6*u, w)
	require.Equal(t, 5*u, h)
}

func lum(r *gpu.Raster, x, y int) int {
	p := pixel(r, x, y)

	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
