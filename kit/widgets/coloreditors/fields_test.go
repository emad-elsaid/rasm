// SPDX-License-Identifier: GPL-3.0-or-later

package coloreditors

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/stretchr/testify/require"
)

func TestNormalBallMappingAndCallback(t *testing.T) {
	var got [3]float64
	ball := NewNormalBall("Direction", [3]float64{0, -2, 0}, NormalBallOpts{
		Size:     new(5.0),
		OnChange: func(v [3]float64) { got = v },
	})
	require.Equal(t, "normal", ball.Type())
	require.Equal(t, "Direction", ball.Label)
	require.InDelta(t, 5, NormalBallSize(ball), 1e-6)
	require.InDelta(t, 5, ball.HeightUnits, 1e-6)
	v := NormalBallValue(ball)
	require.InDelta(t, 0, v[0], 1e-6)
	require.InDelta(t, -1, v[1], 1e-6)
	require.InDelta(t, 0, v[2], 1e-6)
	require.InDelta(t, -1, ball.Color[1], 1e-6, "the normal class keeps signed components")

	root := kit.NewColumn(ball)
	ctx := coretest.Bind(root)
	SetNormalBallValue(ball, [3]float64{1, 2, 2})
	require.InDelta(t, 1.0/3, got[0], 1e-6)
	require.InDelta(t, 2.0/3, got[1], 1e-6)
	require.InDelta(t, 2.0/3, got[2], 1e-6)

	// aiming the sphere reports through the kit's change event
	ctx.Configure(160, 120)
	ctx.Press(ball.X+ball.W/2, ball.Y+ball.H/2, 0)
	require.InDelta(t, 0, got[0], 1e-6)
	require.InDelta(t, 0, got[1], 1e-6)
	require.InDelta(t, 1, got[2], 1e-6)
}

func TestHistogramMappingAndDraw(t *testing.T) {
	h := NewHistogramView([]float64{0, 1, 0}, HistogramOpts{Height: new(4.0)})
	require.Equal(t, "histogram", h.Type())
	require.InDelta(t, 4, h.HeightUnits, 1e-6)

	root := kit.NewColumnWith(kit.StackOpts{Padding: 4}, h)
	ctx := coretest.Bind(root)
	ctx.Configure(200, 120)
	raster := gpu.NewRaster(200, 120)
	ctx.Render(raster, 200, 120, true)
	require.NotZero(t, h.W)
	require.NotZero(t, h.H)
	idx := func(x, y int) uint32 { return raster.Pixels()[y*raster.Width()+x] }
	peak := pixelLum(idx(h.X+h.W/2, h.Y+2))
	back := pixelLum(idx(h.X+2, h.Y+2))
	require.Greater(t, peak, back+30, "the middle bin is the histogram peak")

	// three interleaved channels tint the peaks
	rgb := NewHistogramView([]float64{
		1, 0, 0,
		0, 1, 0,
		0, 0, 1,
	}, HistogramOpts{Height: new(4.0), Channels: 3})
	root2 := kit.NewColumnWith(kit.StackOpts{Padding: 4}, rgb)
	ctx2 := coretest.Bind(root2)
	ctx2.Configure(200, 120)
	raster2 := gpu.NewRaster(200, 120)
	ctx2.Render(raster2, 200, 120, true)
	idx2 := func(x, y int) uint32 { return raster2.Pixels()[y*raster2.Width()+x] }
	red := idx2(rgb.X+3, rgb.Y+8)
	blue := idx2(rgb.X+rgb.W-4, rgb.Y+8)
	require.Greater(t, int((red>>16)&0xff), int(red&0xff)+20)
	require.Greater(t, int(blue&0xff), int((blue>>16)&0xff)+20)

	SetHistogramBins(h, []float64{0, 0, 0}, 1)
	SetHistogramBins(h, []float64{0, 1, 0}, 5)
}

func pixelLum(p uint32) int {
	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}
