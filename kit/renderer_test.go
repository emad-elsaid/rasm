// The frame renderer: its defaults and its frame boundary.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func TestNewRenderer(t *testing.T) {
	rd := NewRenderer()
	require.Equal(t, float32(1), rd.TextScale)
	require.Equal(t, TextShadowStyle(), rd.Shadow)
	require.Equal(t, -1, rd.Underline)
	require.Nil(t, rd.R)
}

func TestRenderer_BeginFrame(t *testing.T) {
	rd := NewRenderer()
	r := gpu.NewRaster(40, 20)
	rd.BeginFrame(r, 40, 20)
	require.Same(t, r, rd.R)
	require.Equal(t, [4]int{0, 0, 40, 20}, rd.Clip)
	rd.ClipPush(5, 5, 10, 10)
	require.Equal(t, [4]int{5, 5, 15, 15}, rd.Clip)
	rd.EndFrame()
	require.Nil(t, rd.R)
	require.Zero(t, len(rd.stack))
	// measuring still works without a raster
	require.Positive(t, rd.FontSize())
}

func TestRenderer_TextWidth(t *testing.T) {
	rd := NewRenderer()
	calls := 0
	r := gpu.NewRaster(1, 1)
	r.AttachSink(&gpu.FuncSink{MeasureTextFunc: func(_ string, _ int, _ float32, _ string) (float32, bool) {
		calls++

		return 321, true
	}})
	rd.BeginFrame(r, 1, 1)
	rd.EndFrame()

	require.Equal(t, float32(321), rd.TextWidth("long text", false))
	require.Equal(t, 1, calls)
}

var testRD = NewRenderer()

// testFrame points the shared test renderer at r and returns it.
func testFrame(r *gpu.Raster) *Renderer {
	testRD.Theme = ActiveTheme()
	testRD.BeginFrame(r, r.Width(), r.Height())

	return testRD
}

var ImeCompOf = imeComp

var SharedFrame = testFrame

func SharedRD() *Renderer {
	return testRD
}

func TestRenderer_RoundBox(t *testing.T) {
	r := drawRig(60, 30)
	testRD.RoundBox(10, 5, 40, 20, 8, CnrTL, [4]float32{1, 1, 1, 1})
	// top-left is rounded away, bottom-left stays square
	require.Zero(t, pixel(r, 10, 5)&0x00FFFFFF)
	require.NotZero(t, pixel(r, 10, 24)&0x00FFFFFF)
}

func TestRenderer_TextIn(t *testing.T) {
	t.Run("TextInEllipsizes", func(t *testing.T) {
		r := gpu.NewRaster(200, 24)
		testFrame(r)
		testRD.ClipReset(200, 24)
		// wide text in a narrow rect: drawn, and narrower than the full text
		full := "the quick brown fox jumps over the lazy dog"
		rect := R(0, 0, 80, 24)
		drawn := testRD.TextIn(rect, full, ActiveTheme().Text, AlignLeft, false)
		require.Less(t, drawn, testRD.TextWidth(full, false))
		require.Greater(t, drawn, float32(10))
	})

	t.Run("EllipsisAlwaysDraws", func(t *testing.T) {
		r := gpu.NewRaster(40, 20)
		testFrame(r)
		testRD.ClipReset(40, 20)
		w := testRD.TextIn(R(0, 0, 6, 20), "some long text", ActiveTheme().Text, AlignLeft, false)
		require.Greater(t, w, float32(0)) // at least the ellipsis
	})
}

func TestRenderer_ClipPush(t *testing.T) {
	r := gpu.NewRaster(50, 20)
	testFrame(r)
	testRD.ClipReset(50, 20)
	testRD.ClipPush(10, 10, 5, 5) // intersects [10..15]
	testRD.ClipPush(20, 20, 5, 5) // empty: everything is clipped now
	testRD.Fill(0, 0, 50, 20, [4]uint8{255, 255, 255, 255})

	for _, p := range r.Pixels() {
		require.Zero(t, p)
	}
	testRD.ClipPop() // back to [10..15]
	testRD.Fill(0, 0, 50, 20, [4]uint8{255, 255, 255, 255})
	require.NotZero(t, pxAt(r, 12, 12))
	require.Zero(t, pxAt(r, 0, 0))
}
