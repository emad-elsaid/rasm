// Tests for the raster port, verified against upstream gpu_raster.c math.
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"image/color"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func px(r *Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func TestBlendRounding(t *testing.T) {
	// upstream's own invariant: 60% black over white is 102, as a browser makes it
	require.Equal(t, uint32(0x00666666), blend(0x00FFFFFF, 0x00000000, 154, false))
	require.Equal(t, uint32(0x00FFFFFF), blend(0x00FFFFFF, 0x00000000, 0, false)) // f=0: d unchanged
	require.Equal(t, uint32(0x00FF0000), blend(0x0000FF00, 0x00FF0000, 256, false))
}

func TestFMinFMaxFIgnoreNaN(t *testing.T) {
	nan := float32(math.NaN())
	// C libm fminf/fmaxf return the other operand, unlike Go's min/max.
	require.Equal(t, float32(2), fminf(nan, 2))
	require.Equal(t, float32(2), fminf(2, nan))
	require.Equal(t, float32(2), fmaxf(nan, 2))
	require.Equal(t, float32(2), fmaxf(2, nan))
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

	v := r.View(10, 20, 30, 60)
	v.FillRect(0, 0, 100, 100, red)

	require.Equal(t, uint32(0x00FF0000), px(r, 10, 20))
	require.Equal(t, uint32(0x00FF0000), px(r, 29, 59))
	require.Equal(t, uint32(0), px(r, 9, 20))
	require.Equal(t, uint32(0), px(r, 10, 19))

	r.FillRect(9, 20, 1, 1, red)
	require.Equal(t, uint32(0x00FF0000), px(r, 9, 20))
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

func TestEllipseCoverage(t *testing.T) {
	r := NewRaster(20, 16)
	red := [4]float32{1, 0, 0, 1}
	r.Ellipse(10, 8, 6, 3, 0, red)
	require.Equal(t, uint32(0x00FF0000), px(r, 10, 8))
	require.Equal(t, uint32(0x00FF0000), px(r, 14, 8))
	require.Equal(t, uint32(0), px(r, 16, 10))
	require.Equal(t, uint32(0), px(r, 2, 14))
}

func TestEllipseDegeneratesToCircle(t *testing.T) {
	a := NewRaster(12, 12)
	b := NewRaster(12, 12)
	red := [4]float32{1, 0, 0, 1}
	a.Ellipse(6, 6, 4, 4, 0, red)
	b.Circle(6, 6, 4, 0, red)
	require.Equal(t, a.Pixels(), b.Pixels())
}

func TestShadowSmoothstepFalloff(t *testing.T) {
	r := NewRaster(60, 40)
	bg := [4]float32{0x60 / 255.0, 0x60 / 255.0, 0x60 / 255.0, 1}
	r.FillRect(0, 0, 60, 40, bg)
	r.Shadow(4, 4, 40, 20, 4, 8, 0.5)
	require.Equal(t, uint32(0x00606060), px(r, 24, 14)) // inside the box: covered
	require.Equal(t, uint32(0x00303030), px(r, 24, 24)) // half strength just below
	require.Equal(t, uint32(0x003B3B3B), px(r, 24, 28)) // smoothstep at d = 2.5
	require.Equal(t, uint32(0x00606060), px(r, 24, 33)) // beyond reach: untouched
}

func TestBoxShadowGaussian(t *testing.T) {
	r := NewRaster(64, 48)
	bg := [4]float32{0x10 / 255.0, 0x10 / 255.0, 0x10 / 255.0, 1}
	r.FillRect(0, 0, 64, 48, bg)
	shape := [4]float32{10, 10, 40, 20}
	white := [4]float32{1, 1, 1, 1}
	r.BoxShadow(shape, 4, 6, white, shape, 4)
	require.Equal(t, uint32(0x00101010), px(r, 30, 20))    // inside the box: covered
	require.NotEqual(t, uint32(0x00101010), px(r, 53, 20)) // just outside: lit
	require.Greater(t, px(r, 53, 20), px(r, 59, 20))       // fades with distance
}

func TestPolygonEvenOddCoverage(t *testing.T) {
	r := NewRaster(20, 20)
	red := [4]float32{1, 0, 0, 1}
	r.Polygon([][2]float32{{2, 2}, {18, 2}, {10, 18}}, red)
	require.Equal(t, uint32(0x00FF0000), px(r, 10, 10)) // interior
	require.Equal(t, uint32(0x00BF0000), px(r, 2, 2))   // corner: 0.75 subsample coverage
	require.Equal(t, uint32(0), px(r, 10, 1))           // above the apex
	require.Equal(t, uint32(0), px(r, 16, 13))          // outside the slope
}

func TestTrianglesTopLeftRule(t *testing.T) {
	r := NewRaster(20, 20)
	blue := [4]float32{0, 0, 1, 1}
	red := [4]float32{1, 0, 0, 1}
	// quad split along the (2,2)-(18,18) diagonal: tri1 below, tri2 above
	r.Triangles([][2]float32{{2, 2}, {18, 2}, {18, 18}}, [][4]float32{blue, blue, blue})
	r.Triangles([][2]float32{{2, 2}, {18, 18}, {2, 18}}, [][4]float32{red, red, red})
	require.Equal(t, uint32(0x00FF0000), px(r, 10, 10)) // on the edge: tri2's alone
	require.Equal(t, uint32(0x000000FF), px(r, 11, 10)) // below the diagonal: tri1
	require.Equal(t, uint32(0x00FF0000), px(r, 9, 10))  // above the diagonal: tri2
}

func TestTrianglesGouraudInterpolation(t *testing.T) {
	r := NewRaster(20, 20)
	r.Triangles([][2]float32{{2, 2}, {18, 2}, {10, 18}},
		[][4]float32{{1, 0, 0, 1}, {0, 1, 0, 1}, {0, 0, 1, 1}})
	// barycentric at (10.5, 10.5): (52, 68, 136) / 256 -> (52, 68, 135) after paint rounding
	require.Equal(t, uint32(0x00344487), px(r, 10, 10))
}

func TestPointsAreDiscs(t *testing.T) {
	r := NewRaster(20, 20)
	white := [4]float32{1, 1, 1, 1}
	r.Points([][2]float32{{6, 6}, {14, 12}}, [][4]float32{white, white}, 3)
	require.Equal(t, uint32(0x00FFFFFF), px(r, 6, 6))
	require.Equal(t, uint32(0x00FFFFFF), px(r, 14, 12))
	require.Equal(t, uint32(0), px(r, 6, 9)) // radius 1.5: only the center pixel
}

func TestGradientBilinearCorners(t *testing.T) {
	r := NewRaster(10, 10)
	tl := [4]float32{1, 0, 0, 1}
	tr := [4]float32{0, 1, 0, 1}
	br := [4]float32{0, 0, 1, 1}
	bl := [4]float32{1, 1, 0, 1}
	r.Gradient(0, 0, 10, 10, tl, tr, br, bl)
	require.Equal(t, uint32(0x00F21801), px(r, 0, 0)) // u = v = 0.05
	require.Equal(t, uint32(0x00737E4D), px(r, 5, 5)) // u = v = 0.55
}

func TestHSVCircleLayout(t *testing.T) {
	r := NewRaster(42, 42)
	r.HSVCircle(21, 21, 20, 1)
	require.Equal(t, byte(0xFF), byte(px(r, 21, 38)>>16)) // bottom: red lane saturated
	require.Equal(t, byte(0xFF), byte(px(r, 21, 4)))      // top: blue lane saturated
	require.Equal(t, uint32(0), px(r, 41, 41))            // outside the wheel

	half := NewRaster(42, 42)
	half.HSVCircle(21, 21, 20, 0.5)
	require.Equal(t, byte(0x80), byte(px(half, 21, 38)>>16)) // value scales it
}

func TestSphereLighting(t *testing.T) {
	r := NewRaster(24, 24)
	r.Sphere(12, 12, 8, [3]float32{0, 0, 1}, [4]float32{0.2, 0.4, 0.6, 1})
	require.Equal(t, byte(0xFF), byte(px(r, 12, 12))) // center: blue saturates
	require.Equal(t, uint32(0), px(r, 22, 22))        // outside

	lum := func(rt *Raster, x, y int) int { // rough luminance
		v := int(px(rt, x, y))

		return (v>>16&0xFF)*3 + (v>>8&0xFF)*6 + (v&0xFF)*2
	}
	left := NewRaster(24, 24)
	left.Sphere(12, 12, 8, [3]float32{-1, 0.2, 0.8}, [4]float32{0.2, 0.4, 0.6, 1})
	require.Greater(t, lum(left, 4, 12), lum(left, 20, 12)) // the lit side lights up
}

func frameHash(r *Raster) string {
	sum := sha256.Sum256(uint32Bytes(r.Pixels()))

	return hex.EncodeToString(sum[:])
}

func TestGoldenFrames(t *testing.T) {
	golden := map[string]string{
		"fill":      "bf2a47a0d72deaab49da8a66077b507441e14725b3d3f1636d5307851caf11e2",
		"round":     "40d4f41027ccc4f8278e0ed5ecc398e188d66d65085bc608a7043cb838ce40bd",
		"widget":    "580b9ab9ceb3c948348ca0dbe7d9649f7cf044feeb8ec0a4bed368ba1e8f4799",
		"line":      "36264bedc00af6faedaf2ba73bed28d3fe13c99730da4c37302032c1703fecdc",
		"ellipse":   "44d6bdb9abd48652b1a3b81b628e54c3d9b423d06ad56cea1ffccb094446444a",
		"shadow":    "57536f6bd64cf645c4d4d6275551dd37e9dd1ad174f615043ba39e268c11a4ed",
		"polygon":   "7604f8136d285ab35b7b84ca24342b231eff87eaf64e78c367b87ee79c84d971",
		"triangles": "fce6cc7922a26229316fc8ed989e84738b58e3933af221e3ace2b0f4baacb45e",
		"gradient":  "7eba9840bdb06b71211ce023a4345988cc431ed9264f8e19b2129f5f975aa69c",
		"hsv":       "319e2c403240343b5fb0a1fb3e9831fa61901ba15e4adc6ecc63ec527df57b40",
		"sphere":    "91a5be62436d33c921e018c3e6aa3226729568a2175bf124e5e5d9c4db125bb7",
	}
	check := func(name string, r *Raster) { require.Equal(t, golden[name], frameHash(r)) }
	fill := NewRaster(64, 48)
	fill.FillRect(3.5, 2.5, 30, 20, [4]float32{1, 0.5, 0.25, 0.75})
	check("fill", fill)

	round := NewRaster(64, 48)
	round.RoundRect(2.5, 3.5, 40, 30, 6, [4]float32{0.2, 0.8, 0.4, 0.9})
	check("round", round)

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
	check("widget", widget)

	line := NewRaster(64, 48)
	line.Line(4, 4, 60, 44, 2, [4]float32{1, 1, 1, 1})
	line.Line(4, 40, 60, 8, 1, [4]float32{1, 0.6, 0, 1})
	check("line", line)

	ellipse := NewRaster(64, 48)
	ellipse.Ellipse(32, 24, 24, 12, 0, [4]float32{0.9, 0.5, 0.1, 0.85})
	ellipse.Ellipse(16, 38, 8, 8, 1.5, [4]float32{0.2, 0.9, 0.4, 1})
	check("ellipse", ellipse)

	shadow := NewRaster(64, 48)
	shadow.FillRect(0, 0, 64, 48, [4]float32{0.4, 0.4, 0.4, 1})
	shadow.Shadow(12, 8, 40, 24, 5, 9, 0.6)
	shape := [4]float32{8, 28, 36, 12}
	shadow.BoxShadow(shape, 4, 5, [4]float32{1, 1, 1, 0.5}, shape, 4)
	check("shadow", shadow)

	polygon := NewRaster(64, 48)
	polygon.Polygon([][2]float32{{8, 8}, {40, 16}, {56, 40}, {16, 38}}, [4]float32{0.3, 0.8, 0.5, 0.9})
	polygon.Polygon([][2]float32{{24, 10}, {34, 10}, {29, 18}}, [4]float32{0.9, 0.3, 0.2, 1})
	check("polygon", polygon)

	triangles := NewRaster(64, 48)
	triangles.Triangles(
		[][2]float32{{6, 6}, {58, 6}, {58, 42}, {6, 42}, {6, 6}},
		[][4]float32{{1, 0, 0, 1}, {0, 1, 0, 1}, {0, 0, 1, 1}, {1, 1, 0, 1}, {1, 0, 0, 1}})
	check("triangles", triangles)

	checkColorFrames(check)
}

func checkColorFrames(check func(string, *Raster)) {
	gradient := NewRaster(64, 48)
	gradient.Gradient(4, 4, 56, 40,
		[4]float32{1, 0, 0, 1}, [4]float32{0, 1, 0, 1},
		[4]float32{0, 0, 1, 1}, [4]float32{1, 1, 0, 1})
	check("gradient", gradient)

	hsv := NewRaster(64, 48)
	hsv.HSVCircle(32, 24, 20, 0.9)
	check("hsv", hsv)

	sphere := NewRaster(64, 48)
	sphere.Sphere(20, 24, 14, [3]float32{-0.4, 0.6, 0.7}, [4]float32{0.95, 0.45, 0.1, 1})
	sphere.Sphere(46, 24, 10, [3]float32{0, 0, 1}, [4]float32{0.2, 0.5, 0.9, 1})
	check("sphere", sphere)
}

func TestTextureRegistryStopsAtRepresentableSlots(t *testing.T) {
	resetRegistry()
	defer resetRegistry()

	var last int
	for i := range texMaxSlots {
		last = TextureCreate(1, 1, nil, 0)
		require.NotZero(t, last, "slot %d", i)
	}
	_, _, ok := TextureSize(last)
	require.True(t, ok, "the final slot's id must resolve")
	require.Zero(t, TextureCreate(1, 1, nil, 0), "a full registry refuses before allocating")
	TextureFree(last)
	require.NotZero(t, TextureCreate(1, 1, nil, 0), "a freed slot is reusable")
}

func TestTextureUpdateSurvivesHugeGeometry(t *testing.T) {
	resetRegistry()
	defer resetRegistry()
	id := TextureCreate(2, 2, nil, 0)
	px := make([]byte, 16)
	require.NotPanics(t, func() {
		require.True(t, TextureUpdate(id, math.MaxInt, 0, 1, 1, px, 0))
		require.True(t, TextureUpdate(id, 0, 0, math.MaxInt, math.MaxInt, px, 0))
		require.True(t, TextureUpdate(id, math.MinInt, math.MinInt, math.MaxInt, math.MaxInt, px, 4))
	})
	_, _, _, gen, _ := TextureData(id)
	require.Equal(t, uint32(1), gen, "a rejected copy does not advance the generation")
	require.True(t, TextureUpdate(id, 1, 1, 1, 1, px, 0))
	_, _, _, gen, _ = TextureData(id)
	require.Equal(t, uint32(2), gen)
}

func TestMesh32RejectsHugeIndices(t *testing.T) {
	r := NewRaster(8, 8)
	vtx := []MeshVertex{{X: 0, Y: 0, Col: 0xFFFFFFFF}, {X: 4, Y: 0, Col: 0xFFFFFFFF}, {X: 0, Y: 4, Col: 0xFFFFFFFF}}
	clip := [4]float32{0, 0, 8, 8}
	require.NotPanics(t, func() {
		r.Mesh32(vtx, []uint32{0, 1, 0xFFFFFFFF, 0x80000000, 1, 2}, 0, 0, &clip, 0, 0)
	})
	require.Equal(t, 0, clampIndex(0))
	require.Equal(t, maxInt, clampIndex(math.MaxUint64))
}

func TestDrawImageIgnoresShortStorage(t *testing.T) {
	r := NewRaster(4, 4)

	for _, p := range []*Pixmap{
		{W: 2, H: 2, Format: PixmapARGB, PX: []uint32{0xFFFFFFFF}},
		{W: 2, H: 2, Format: PixmapNV12BT709, NV12: []byte{1, 2, 3}},
		{W: 3, H: 2, Format: PixmapNV12BT709, NV12: make([]byte, 64)},
		{W: math.MaxInt, H: 2, Format: PixmapARGB, PX: []uint32{1}},
	} {
		require.False(t, pixmapStorageOK(p))
		require.NotPanics(t, func() { r.DrawImage(0, 0, 2, 2, p, nil, 1, 0) })
		r.AttachSink(&FuncSink{TrianglesFunc: func([][2]float32, [][4]float32) {}})
		require.NotPanics(t, func() { r.DrawImage(0, 0, 2, 2, p, nil, 1, 0) })
		r.DetachSink()
	}
	require.True(t, pixmapStorageOK(&Pixmap{W: 2, H: 2, Format: PixmapARGB, PX: make([]uint32, 4)}))
	require.True(t, pixmapStorageOK(&Pixmap{W: 2, H: 2, Format: PixmapNV12BT709, NV12: make([]byte, 6)}))
}
