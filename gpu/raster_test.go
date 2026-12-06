// Tests for the raster port, verified against upstream gpu_raster.c math.
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"image/color"
	"testing"

	"github.com/stretchr/testify/require"
)

func px(r *Raster, x, y int) uint32 { return r.Pixels()[y*r.Width()+x] }

func TestBlendRounding(t *testing.T) {
	// upstream's own invariant: 60% black over white is 102, as a browser makes it
	require.Equal(t, uint32(0x00666666), blend(0x00FFFFFF, 0x00000000, 154, false))
	require.Equal(t, uint32(0x00FFFFFF), blend(0x00FFFFFF, 0x00000000, 0, false)) // f=0: d unchanged
	require.Equal(t, uint32(0x00FF0000), blend(0x0000FF00, 0x00FF0000, 256, false))
}

func TestPaintFromRoundsToNearest(t *testing.T) {
	p := paintFrom(0, [4]float32{1, 0, 0, 1})
	require.Equal(t, uint32(0x00FF0000), p.rgb)
	require.Equal(t, 256, p.a)
	p = paintFrom(0, [4]float32{0, 0.5, 0, 0.5})
	require.Equal(t, uint32(0x00008000), p.rgb)
	require.Equal(t, 128, p.a)
	p = paintFrom(0xFF000000, [4]float32{1, 0, 0, 1})
	require.Equal(t, uint32(0xFFFF0000), p.rgb)
}

func TestPutCovThresholds(t *testing.T) {
	black := paintFrom(0, [4]float32{1, 1, 1, 1})
	v := uint32(0)
	putCov(&v, black, 0, false)
	require.Equal(t, uint32(0), v)
	putCov(&v, black, 1, false)
	require.Equal(t, uint32(0x00FFFFFF), v)
	v = 0
	putCov(&v, black, 0.5, false)
	require.Equal(t, uint32(0x00808080), v)
	v = 0
	putCov(&v, black, 0.001, false) // below half a step: no write
	require.Equal(t, uint32(0), v)
}

func TestNewRasterClampsSize(t *testing.T) {
	r := NewRaster(0, -5)
	require.Equal(t, 1, r.Width())
	require.Equal(t, 1, r.Height())
	require.Len(t, r.Pixels(), 1)
}

func TestFillRectFractionalEdges(t *testing.T) {
	r := NewRaster(10, 10)
	red := [4]float32{1, 0, 0, 1}
	r.FillRect(0.5, 0, 4, 4, red)
	require.Equal(t, uint32(0x00800000), px(r, 0, 0)) // half covered
	require.Equal(t, uint32(0x00FF0000), px(r, 1, 0))
	require.Equal(t, uint32(0x00FF0000), px(r, 3, 0))
	require.Equal(t, uint32(0x00800000), px(r, 4, 0)) // half covered
	require.Equal(t, uint32(0x00FF0000), px(r, 2, 3))
	require.Equal(t, uint32(0), px(r, 0, 4)) // one past the rect
	require.Equal(t, uint32(0), px(r, 5, 0))
}

func TestFrameRectThinIsFourSpans(t *testing.T) {
	r := NewRaster(20, 20)
	white := [4]float32{1, 1, 1, 1}
	r.FrameRect(2, 2, 10, 6, 1, white)
	require.Equal(t, uint32(0x00FFFFFF), px(r, 2, 2))  // top edge
	require.Equal(t, uint32(0x00FFFFFF), px(r, 11, 2)) // top edge, last column
	require.Equal(t, uint32(0x00FFFFFF), px(r, 2, 4))  // left edge
	require.Equal(t, uint32(0x00FFFFFF), px(r, 11, 4)) // right edge
	require.Equal(t, uint32(0x00FFFFFF), px(r, 11, 7)) // bottom edge
	require.Equal(t, uint32(0), px(r, 4, 4))           // hollow center
	require.Equal(t, uint32(0), px(r, 3, 9))           // one past
}

func TestRoundRectCoverage(t *testing.T) {
	r := NewRaster(10, 10)
	red := [4]float32{1, 0, 0, 1}
	r.RoundRect(0, 0, 8, 8, 3, red)
	require.Equal(t, uint32(0), px(r, 0, 0))          // outside the corner
	require.Equal(t, uint32(0x00FF0000), px(r, 1, 1)) // inside the corner
	require.Equal(t, uint32(0x00FF0000), px(r, 0, 3)) // left edge, straight part
	require.Equal(t, uint32(0x00FF0000), px(r, 3, 0)) // top edge, straight part
	require.Equal(t, uint32(0x00FF0000), px(r, 4, 4)) // center
	require.Greater(t, px(r, 0, 1), uint32(0))        // rim: partial coverage
	require.Less(t, px(r, 0, 1), uint32(0x00FF0000))
}

func TestCircleCoverage(t *testing.T) {
	r := NewRaster(12, 12)
	red := [4]float32{1, 0, 0, 1}
	r.Circle(5, 5, 3, 0, red)
	require.Equal(t, uint32(0x00FF0000), px(r, 5, 5)) // center
	require.Equal(t, uint32(0x00FF0000), px(r, 4, 5)) // well inside
	require.Equal(t, uint32(0x00F20000), px(r, 2, 5)) // dist sqrt(6.5): cov .95, blend rounds to 242
	require.Equal(t, uint32(0x00F20000), px(r, 5, 2))
	require.Equal(t, uint32(0), px(r, 1, 5))
	require.Equal(t, uint32(0), px(r, 2, 2))
}

func TestLineAxisAlignedIsExact(t *testing.T) {
	r := NewRaster(12, 12)
	white := [4]float32{1, 1, 1, 1}
	r.Line(2, 3, 9, 3, 1, white)
	require.Equal(t, uint32(0x00FFFFFF), px(r, 2, 3)) // span covers pixels 2..8
	require.Equal(t, uint32(0x00FFFFFF), px(r, 8, 3))
	require.Equal(t, uint32(0), px(r, 9, 3)) // integer coords address right/below
	require.Equal(t, uint32(0), px(r, 2, 2))
	require.Equal(t, uint32(0), px(r, 2, 4))
}

func TestWidgetBaseLayers(t *testing.T) {
	r := NewRaster(32, 24)
	bg := [4]float32{48.0 / 255, 48.0 / 255, 48.0 / 255, 1}
	r.FillRect(0, 0, 32, 24, bg)
	r.WidgetBase(&WidgetBase{
		Rect:    [4]float32{2, 2, 20, 10},
		Rad:     4,
		Radi:    4,
		Corners: CornerAll,
		Inner1:  [4]float32{0.2, 0.4, 0.6, 1},
		Inner2:  [4]float32{0.1, 0.2, 0.3, 1},
		Outline: [4]float32{0, 0, 0, 1},
		Emboss:  [4]float32{1, 1, 1, 0.5},
	})
	require.Equal(t, uint32(0x00303030), px(r, 12, 1))  // above the box: untouched bg
	require.Equal(t, uint32(0x00000000), px(r, 12, 2))  // top outline band
	require.Equal(t, uint32(0x002E5C8B), px(r, 12, 4))  // inner gradient at t = 3/16
	require.Equal(t, uint32(0x00000000), px(r, 12, 11)) // bottom outline band
	require.Equal(t, uint32(0x00989898), px(r, 12, 12)) // emboss line below, half white
}

func TestWidgetLegacyGradientAndEmboss(t *testing.T) {
	r := NewRaster(32, 24)
	r.Widget(2, 2, 20, 10, 4, CornerAll,
		&[4]float32{1, 0, 0, 1}, &[4]float32{0, 0, 1, 1},
		&[4]float32{0, 0, 0, 1}, 1, &[4]float32{1, 1, 1, 0.5})
	// row gradient: t = (sy - y) / h, interpolated red -> blue
	require.Equal(t, uint32(0x00D90026), px(r, 12, 3))  // t = 0.15: 217, 0, 38
	require.Equal(t, uint32(0x002600D9), px(r, 12, 10)) // t = 0.85: 38, 0, 217
	require.Equal(t, uint32(0x00808080), px(r, 12, 12)) // emboss line below the box
	require.Equal(t, uint32(0), px(r, 12, 13))          // nothing past the emboss
}

func TestDamageFullThenNone(t *testing.T) {
	r := NewRaster(100, 80)
	r.EndFrame()
	require.Equal(t, [][4]int{{0, 0, 100, 80}}, r.Damage())
	r.EndFrame()
	require.Empty(t, r.Damage())
}

func TestDamageTileGranularityAndMerge(t *testing.T) {
	r := NewRaster(100, 80)
	red := [4]float32{1, 0, 0, 1}
	r.EndFrame()
	r.FillRect(10, 10, 5, 5, red)
	r.EndFrame()
	require.Equal(t, [][4]int{{0, 0, 64, 32}}, r.Damage())
	r.FillRect(10, 10, 5, 40, red) // spans two tile rows: the rects merge
	r.EndFrame()
	require.Equal(t, [][4]int{{0, 0, 64, 64}}, r.Damage())
}

func TestClipConfinesDrawing(t *testing.T) {
	r := NewRaster(20, 20)
	red := [4]float32{1, 0, 0, 1}
	r.SetClip(5, 5, 10, 10)
	r.FillRect(0, 0, 20, 20, red)
	r.BeginFrame(20, 20) // resets the clip
	require.Equal(t, uint32(0x00FF0000), px(r, 5, 5))
	require.Equal(t, uint32(0x00FF0000), px(r, 14, 14))
	require.Equal(t, uint32(0), px(r, 4, 5))
	require.Equal(t, uint32(0), px(r, 15, 15))
}

func TestClearZeroesWithinClip(t *testing.T) {
	r := NewRaster(20, 20)
	red := [4]float32{1, 0, 0, 1}
	r.FillRect(0, 0, 20, 20, red)
	r.Clear(2, 3, 4, 5)
	require.Equal(t, uint32(0), px(r, 2, 3))
	require.Equal(t, uint32(0), px(r, 5, 7))
	require.Equal(t, uint32(0x00FF0000), px(r, 1, 3))
	require.Equal(t, uint32(0x00FF0000), px(r, 6, 8))
}

func TestViewSharesPixelsAndClips(t *testing.T) {
	r := NewRaster(100, 80)
	red := [4]float32{1, 0, 0, 1}
	var v Raster
	r.View(&v, 10, 20, 30, 60)
	v.FillRect(0, 0, 100, 100, red)
	require.Equal(t, uint32(0x00FF0000), px(r, 10, 20))
	require.Equal(t, uint32(0x00FF0000), px(r, 29, 59))
	require.Equal(t, uint32(0), px(r, 9, 20))
	require.Equal(t, uint32(0), px(r, 10, 19))
}

func TestAlphaModeKeepsAlphaByte(t *testing.T) {
	r := NewRaster(10, 10)
	r.SetAlpha(true)
	red := [4]float32{1, 0, 0, 1}
	r.FillRect(0, 0, 10, 10, red)
	require.True(t, r.Alpha())
	require.Equal(t, uint32(0xFFFF0000), px(r, 5, 5))
}

func TestImageOpaqueModeIsFullyOpaque(t *testing.T) {
	r := NewRaster(4, 4)
	r.FillRect(0, 0, 4, 4, [4]float32{1, 0, 0, 1})
	require.Equal(t, color.NRGBA{R: 255, A: 255}, r.Image().NRGBAAt(2, 2))
}

func TestImageUnpremultipliesAlphaMode(t *testing.T) {
	r := NewRaster(4, 4)
	r.SetAlpha(true)
	r.FillRect(0, 0, 2, 4, [4]float32{1, 0, 0, 0.5})
	img := r.Image()
	require.Equal(t, color.NRGBA{R: 255, A: 128}, img.NRGBAAt(1, 3))
	require.Equal(t, color.NRGBA{}, img.NRGBAAt(3, 1))
}

func TestImageClampsInvalidPremultipliedPixels(t *testing.T) {
	r := NewRaster(1, 1)
	r.SetAlpha(true)
	r.Pixels()[0] = 0x01FF0000 // external write: channel 255 > alpha 1
	require.Equal(t, color.NRGBA{R: 255, A: 1}, r.Image().NRGBAAt(0, 0))
}

func uint32Bytes(px []uint32) []byte {
	b := make([]byte, 4*len(px))
	for i, v := range px {
		binary.LittleEndian.PutUint32(b[4*i:], v)
	}
	return b
}

func frameHash(r *Raster) string {
	sum := sha256.Sum256(uint32Bytes(r.Pixels()))
	return hex.EncodeToString(sum[:])
}

func TestGoldenFrames(t *testing.T) {
	golden := map[string]string{
		"fill":   "bf2a47a0d72deaab49da8a66077b507441e14725b3d3f1636d5307851caf11e2",
		"round":  "40d4f41027ccc4f8278e0ed5ecc398e188d66d65085bc608a7043cb838ce40bd",
		"widget": "580b9ab9ceb3c948348ca0dbe7d9649f7cf044feeb8ec0a4bed368ba1e8f4799",
		"line":   "36264bedc00af6faedaf2ba73bed28d3fe13c99730da4c37302032c1703fecdc",
	}
	fill := NewRaster(64, 48)
	fill.FillRect(3.5, 2.5, 30, 20, [4]float32{1, 0.5, 0.25, 0.75})
	if got := frameHash(fill); golden["fill"] == "PENDING" {
		t.Logf("fill: %s", got)
	} else {
		require.Equal(t, golden["fill"], got)
	}

	round := NewRaster(64, 48)
	round.RoundRect(2.5, 3.5, 40, 30, 6, [4]float32{0.2, 0.8, 0.4, 0.9})
	if got := frameHash(round); golden["round"] == "PENDING" {
		t.Logf("round: %s", got)
	} else {
		require.Equal(t, golden["round"], got)
	}

	widget := NewRaster(64, 48)
	widget.WidgetBase(&WidgetBase{
		Rect: [4]float32{8, 6, 44, 26},
		Rad:  5, Radi: 5,
		Corners: CornerTopLeft | CornerTopRight | CornerBottomRight,
		Inner1:  [4]float32{0.25, 0.25, 0.28, 1},
		Inner2:  [4]float32{0.12, 0.12, 0.14, 1},
		Outline: [4]float32{0, 0.05, 0.1, 0.6},
		Emboss:  [4]float32{1, 1, 1, 0.25},
	})
	if got := frameHash(widget); golden["widget"] == "PENDING" {
		t.Logf("widget: %s", got)
	} else {
		require.Equal(t, golden["widget"], got)
	}

	line := NewRaster(64, 48)
	line.Line(4, 4, 60, 44, 2, [4]float32{1, 1, 1, 1})
	line.Line(4, 40, 60, 8, 1, [4]float32{1, 0.6, 0, 1})
	if got := frameHash(line); golden["line"] == "PENDING" {
		t.Logf("line: %s", got)
	} else {
		require.Equal(t, golden["line"], got)
	}
}
