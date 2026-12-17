// Tests for the color ramp, curve mapping, normal ball and histogram:
// evaluation, stops, channels, hit tests, property round-trips and
// pixels of each class.
// SPDX-License-Identifier: GPL-3.0-or-later
package coloreditors

import (
	"math"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func lum(r *gpu.Raster, x, y int) int {
	p := pixel(r, x, y)

	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func TestRampDefaultsAndEvaluate(t *testing.T) {
	kit.SetScale(1)
	ramp := NewRamp()
	require.NotNil(t, ramp)
	require.Equal(t, "ramp", ramp.Type())
	require.Equal(t, 2, RampCount(ramp))
	require.Equal(t, 0, RampActive(ramp))

	pos, c, ok := RampGet(ramp, 0)
	require.True(t, ok)
	require.InDelta(t, 0, pos, 0)
	require.Equal(t, [4]float32{0, 0, 0, 1}, c)
	pos, c, ok = RampGet(ramp, 1)
	require.True(t, ok)
	require.InDelta(t, 1, pos, 0)
	require.Equal(t, [4]float32{1, 1, 1, 1}, c)

	_, _, ok = RampGet(ramp, -1)
	require.False(t, ok)
	_, _, ok = RampGet(ramp, RampCount(ramp))
	require.False(t, ok)

	out := RampEvaluate(ramp, 0)
	require.Equal(t, [4]float32{0, 0, 0, 1}, out)
	out = RampEvaluate(ramp, 0.5)
	require.InDelta(t, 0.5, out[0], 1e-6)
	require.InDelta(t, 0.5, out[1], 1e-6)
	out = RampEvaluate(ramp, 1)
	require.Equal(t, [4]float32{1, 1, 1, 1}, out)
	// before the first and after the last stop: clamped
	out = RampEvaluate(ramp, -2)
	require.Equal(t, [4]float32{0, 0, 0, 1}, out)
	out = RampEvaluate(ramp, 3)
	require.Equal(t, [4]float32{1, 1, 1, 1}, out)

	// ease (smoothstep): x=0.25 -> 0.15625
	ramp.SetInterpolation(interpEase)
	out = RampEvaluate(ramp, 0.25)
	require.InDelta(t, 0.15625, out[0], 1e-6)
	// constant: the left stop until the right one is reached
	ramp.SetInterpolation(interpConstant)
	out = RampEvaluate(ramp, 0.99)
	require.Equal(t, [4]float32{0, 0, 0, 1}, out)
	out = RampEvaluate(ramp, 1)
	require.Equal(t, [4]float32{0, 0, 0, 1}, out)
	out = RampEvaluate(ramp, 1.01)
	require.Equal(t, [4]float32{1, 1, 1, 1}, out)
	require.Equal(t, interpConstant, ramp.Interpolation())
}

func TestRampStopEditing(t *testing.T) {
	kit.SetScale(1)
	ramp := NewRamp()
	pos := []float32{0.8, 0, 0.4}
	cols := [][4]float32{
		{1, 0, 0, 1}, {0, 0, 0, 1}, {1, 1, 1, 1},
	}
	RampSet(ramp, pos, cols, 3)
	require.Equal(t, 3, RampCount(ramp))
	require.Equal(t, 0, RampActive(ramp))
	// stored order is untouched; evaluation sorts
	p, c, _ := RampGet(ramp, 0)
	require.InDelta(t, 0.8, p, 1e-6)
	require.Equal(t, [4]float32{1, 0, 0, 1}, c)

	out := RampEvaluate(ramp, 0.2) // black -> white at 0.4, halfway
	require.InDelta(t, 0.5, out[0], 1e-6)
	out = RampEvaluate(ramp, 0.6) // white -> red at 0.8, halfway
	require.InDelta(t, 1, out[0], 1e-6)
	require.InDelta(t, 0.5, out[1], 1e-6)

	// the active stop's color, clamped nowhere by the API
	RampSetActiveColor(ramp, [4]float32{0, 1, 0, 0.5})
	_, c, _ = RampGet(ramp, 0)
	require.Equal(t, [4]float32{0, 1, 0, 0.5}, c)

	ramp.SetActive(2)
	require.Equal(t, 2, RampActive(ramp))
	ramp.SetActivePos(0.25)
	p, _, _ = RampGet(ramp, 2)
	require.InDelta(t, 0.25, p, 1e-6)
	ramp.SetActivePos(2)
	p, _, _ = RampGet(ramp, 2)
	require.InDelta(t, 1, p, 1e-6)
	ramp.AddStopAt(0.5)
	require.Equal(t, 4, RampCount(ramp))
	require.Equal(t, 3, ramp.Active())
	require.Equal(t, 4, ramp.Count())

	checkRampRemoval(t, ramp)
}

func checkRampRemoval(t *testing.T, ramp *Ramp) {
	t.Helper()
	ramp.RemoveActive()
	require.Equal(t, 3, RampCount(ramp))
	require.Equal(t, 1, RampActive(ramp)) // first after sorting (pos 0)

	// down to one stop; further removes are no-ops
	ramp.RemoveActive()
	ramp.RemoveActive()
	require.Equal(t, 1, RampCount(ramp))
	ramp.RemoveActive()
	require.Equal(t, 1, RampCount(ramp))

	// interpolation and active clamp
	ramp.SetInterpolation(99)
	require.Equal(t, interpConstant, ramp.Interpolation())
	ramp.SetActive(99)
	require.Equal(t, 0, RampActive(ramp))
}

func TestRampInteraction(t *testing.T) {
	kit.SetScale(1)
	ramp := NewRamp()
	ramp.X, ramp.Y, ramp.W, ramp.H = 10, 20, 200, 60

	// kit.Ctrl+click adds a stop at the pointer and starts dragging it
	require.Equal(t, 1, ramp.Press(&kit.InputEvent{X: 110, Mods: kit.Ctrl}))
	require.Equal(t, 3, RampCount(ramp))
	require.Equal(t, 2, RampActive(ramp))
	p, c, _ := RampGet(ramp, 2)
	require.InDelta(t, 0.5, p, 1e-6)
	require.InDelta(t, 0.5, c[0], 1e-6)

	// the pointer drags it; kit.Ctrl snaps to tenths
	require.Equal(t, 1, ramp.Drag(&kit.InputEvent{X: 160, Mods: kit.Ctrl}))
	p, _, _ = RampGet(ramp, 2)
	require.InDelta(t, 0.8, p, 1e-6)
	require.Equal(t, 1, ramp.Release(&kit.InputEvent{}))
	require.Equal(t, -1, ramp.data.drag)

	// plain press selects the nearest stop and starts a drag
	require.Equal(t, 1, ramp.Press(&kit.InputEvent{X: 12}))
	require.Equal(t, 0, RampActive(ramp))
	require.Equal(t, 0, ramp.data.drag)

	// Delete removes the active stop
	require.Equal(t, 1, ramp.Key(&kit.InputEvent{Keysym: "Delete"}))
	require.Equal(t, 2, RampCount(ramp))
	// kit.Ctrl+Delete is not a removal
	require.Zero(t, ramp.Key(&kit.InputEvent{Keysym: "Delete", Mods: kit.Ctrl}))
	require.Equal(t, 2, RampCount(ramp))
}

func TestCurveDefaultsAndEvaluate(t *testing.T) {
	kit.SetScale(1)
	curve := NewCurve()
	require.NotNil(t, curve)
	require.Equal(t, "curve", curve.Type())
	require.InDelta(t, 8, curve.HeightUnits, 0)

	for ch := range 4 {
		require.Equal(t, 2, CurveCount(curve, ch))
	}
	xy, ok := CurveGet(curve, -1, 0)
	require.True(t, ok)
	require.Equal(t, [2]float32{0, 0}, xy)
	xy, ok = CurveGet(curve, 4, 1)
	require.True(t, ok)
	require.Equal(t, [2]float32{1, 1}, xy)

	_, ok = CurveGet(curve, 0, -1)
	require.False(t, ok)
	_, ok = CurveGet(curve, 0, 2)
	require.False(t, ok)

	// identity, with clamped ends
	require.InDelta(t, 0.5, CurveEvaluate(curve, 0, 0.5), 1e-6)
	require.InDelta(t, 0, CurveEvaluate(curve, 0, -1), 1e-6)
	require.InDelta(t, 1, CurveEvaluate(curve, 0, 2), 1e-6)

	// a peak: the middle point is hit exactly, values stay in [0,1]
	pts := [][2]float32{{0, 0}, {0.5, 1}, {1, 0}}
	CurveSet(curve, 0, pts, 3)
	require.Equal(t, 3, CurveCount(curve, 0))
	require.InDelta(t, 1, CurveEvaluate(curve, 0, 0.5), 1e-6)

	for _, x := range []float32{0.1, 0.25, 0.4, 0.6, 0.75, 0.9} {
		v := CurveEvaluate(curve, 0, x)
		require.GreaterOrEqual(t, v, float32(0))
		require.LessOrEqual(t, v, float32(1))
	}
	// a flat run stays flat (monotone tangents zero on level segments)
	CurveSet(curve, 0, [][2]float32{{0, 0.5}, {0.5, 0.5}, {1, 0.5}}, 3)

	for _, x := range []float32{0.1, 0.4, 0.6, 0.9} {
		require.InDelta(t, 0.5, CurveEvaluate(curve, 0, x), 1e-6)
	}

	checkCurveChannels(t, curve)
}

func checkCurveChannels(t *testing.T, curve *Curve) {
	t.Helper()
	curve.SetChannelCount(3)
	curve.SetChannel(99)
	require.Equal(t, 2, curve.Channel())
	CurveSet(curve, 2, [][2]float32{{0, 1}, {1, 0}}, 2)
	require.Equal(t, 2, CurveCount(curve, 2))
	require.InDelta(t, 0, CurveEvaluate(curve, 2, 1), 1e-6)
	xy, _ := CurveGet(curve, 2, 0)
	require.Equal(t, [2]float32{0, 1}, xy)
	// out-of-range channels clamp to 3
	require.Equal(t, CurveCount(curve, 3), CurveCount(curve, 7))
}

func TestCurveInteractionAndHitTests(t *testing.T) {
	kit.SetScale(1)
	curve := NewCurve()
	curve.X, curve.Y, curve.W, curve.H = 20, 20, 200, 200

	// a click on the identity curve adds a point there
	require.Equal(t, 1, curve.Press(&kit.InputEvent{X: 120, Y: 120}))
	require.Equal(t, 3, CurveCount(curve, 0))
	require.Equal(t, 2, curve.Selected())
	require.Equal(t, 2, curve.data.drag)

	// dragging moves it; kit.Ctrl snaps to the 1/8 grid
	require.Equal(t, 1, curve.Drag(&kit.InputEvent{X: 70, Y: 170, Mods: kit.Ctrl}))
	xy, _ := CurveGet(curve, 0, 2)
	require.InDelta(t, 0.25, xy[0], 1e-6)
	require.InDelta(t, 0.25, xy[1], 1e-6)
	require.Equal(t, 1, curve.Release(&kit.InputEvent{}))
	require.Equal(t, 2, curve.Selected()) // selection survives the release
	require.Equal(t, -1, curve.data.drag)

	// pressing an existing point selects it (hit test), Delete removes it
	require.Equal(t, 1, curve.Press(&kit.InputEvent{X: 70, Y: 170}))
	require.Equal(t, 2, curve.Selected())
	require.Equal(t, 1, curve.Key(&kit.InputEvent{Keysym: "Delete"}))
	require.Equal(t, 2, CurveCount(curve, 0))
	require.Equal(t, -1, curve.Selected())

	// the two ends cannot be removed
	require.Equal(t, 1, curve.Press(&kit.InputEvent{X: 20, Y: 220}))
	require.Equal(t, 0, curve.Selected())
	curve.RemoveSelected()
	require.Equal(t, 2, CurveCount(curve, 0))

	// kit.Ctrl+click off the curve adds at the pointer
	require.Equal(t, 1, curve.Press(&kit.InputEvent{X: 170, Y: 40, Mods: kit.Ctrl}))
	require.Equal(t, 3, CurveCount(curve, 0))
	xy, _ = CurveGet(curve, 0, 2)
	require.InDelta(t, 0.75, xy[0], 1e-6)
	require.InDelta(t, 0.9, xy[1], 1e-6)
	curve.RemoveSelected()
	require.Equal(t, 2, CurveCount(curve, 0))
	require.Equal(t, -1, curve.Selected())
}

func TestNormalMappingRoundTrip(t *testing.T) {
	kit.SetScale(1)
	n := NewNormal()
	require.NotNil(t, n)
	require.Equal(t, "normal", n.Type())
	require.InDelta(t, 4, n.HeightUnits, 0)
	n.X, n.Y, n.W, n.H = 20, 20, 100, 100
	cx, cy, r := normalGeom(n)

	// center points at the viewer
	require.Equal(t, 1, n.Press(&kit.InputEvent{X: int(cx), Y: int(cy)}))
	require.InDelta(t, 0, n.Color[0], 1e-6)
	require.InDelta(t, 0, n.Color[1], 1e-6)
	require.InDelta(t, 1, n.Color[2], 1e-6)
	require.InDelta(t, 1, n.Color[3], 1e-6)

	// right edge: +X, z = 0; top edge: +Y
	require.Equal(t, 1, n.Drag(&kit.InputEvent{X: int(cx + r), Y: int(cy)}))
	require.InDelta(t, 1, n.Color[0], 1e-6)
	require.InDelta(t, 0, n.Color[1], 1e-6)
	require.InDelta(t, 0, n.Color[2], 1e-6)
	require.Equal(t, 1, n.Drag(&kit.InputEvent{X: int(cx), Y: int(cy - r)}))
	require.InDelta(t, 0, n.Color[0], 1e-6)
	require.InDelta(t, 1, n.Color[1], 1e-6)
	require.InDelta(t, 0, n.Color[2], 1e-6)

	// outside the ball clamps to the rim
	n.Press(&kit.InputEvent{X: int(cx + 2*r), Y: int(cy)})
	require.InDelta(t, 1, n.Color[0], 1e-6)
	require.InDelta(t, 0, n.Color[2], 1e-6)

	// a direction round-trips through the draw-space mapping
	const nx, ny = 0.25, 0.5
	n.Press(&kit.InputEvent{X: int(cx + nx*r), Y: int(cy - ny*r)})
	first := n.Color
	require.InDelta(t, nx, first[0], 1e-6)
	require.InDelta(t, ny, first[1], 1e-6)
	require.InDelta(t, math.Sqrt(1-nx*nx-ny*ny), first[2], 1e-6)
	n.Press(&kit.InputEvent{X: int(cx + first[0]*r), Y: int(cy - first[1]*r)})
	require.InDelta(t, first[0], n.Color[0], 1e-6)
	require.InDelta(t, first[1], n.Color[1], 1e-6)
	require.InDelta(t, first[2], n.Color[2], 1e-6)
}

func TestHistogramSet(t *testing.T) {
	kit.SetScale(1)
	h := NewHistogram()
	require.NotNil(t, h)
	require.Equal(t, "histogram", h.Type())
	require.InDelta(t, 5, h.HeightUnits, 0)

	HistogramSet(h, []float32{0, 1, 0.5}, 3, 1)
	d := h.data
	require.Equal(t, 3, d.n)
	require.Equal(t, 1, d.channels)
	require.Equal(t, []float32{0, 1, 0.5}, d.bins)

	// channels clamp to 1..3
	HistogramSet(h, []float32{0, 1, 0.5}, 3, 0)
	require.Equal(t, 1, h.data.channels)
	HistogramSet(h, []float32{0, 1, 0.5}, 3, 5)
	require.Equal(t, 3, h.data.channels)

	// a single bin still allocates one slot
	HistogramSet(h, []float32{0.25}, 1, 1)
	require.Equal(t, 1, h.data.n)
	require.Len(t, h.data.bins, 1)
}

func TestRampDraw(t *testing.T) {
	kit.SetScale(1)
	r := drawRig(260, 120)
	ramp := NewRamp()
	ramp.X, ramp.Y, ramp.W, ramp.H = 20, 10, 200, 60
	ramp.Draw(testRD)

	bh := bandH(testRD)
	require.Greater(t, bh, 0)
	// the band runs black at the left, white at the right
	left := lum(r, 22, 12+bh/2)
	right := lum(r, 217, 12+bh/2)
	mid := lum(r, 120, 12+bh/2)
	require.Less(t, left, 90)
	require.Greater(t, right, 700)
	require.Greater(t, mid, left+100)
	require.Less(t, mid, right-100)
	// the stop markers are drawn below the band
	marker := 0

	for y := 10 + bh; y < 10+bh+15; y++ {
		for x := 15; x < 230; x++ {
			if lum(r, x, y) > 200 {
				marker++
			}
		}
	}
	require.Greater(t, marker, 5)
}

func TestCurveDraw(t *testing.T) {
	kit.SetScale(1)
	r := drawRig(260, 220)
	curve := NewCurve()
	curve.X, curve.Y, curve.W, curve.H = 20, 20, 200, 160
	curve.Draw(testRD)

	back := kit.RGBA(testRD.ThemeSnapshot().Curve.Inner)
	// above the identity curve is the backdrop, below it the fill
	above := pixel(r, 40, 40)
	below := pixel(r, 190, 150)
	require.InDelta(t, float64(back[0])*255, float64((above>>16)&0xff), 3)
	require.NotEqual(t, above, below)
	// the diagonal curve is stroked in the (black) inner_sel
	onCurve := lum(r, 120, 100)
	require.Less(t, onCurve, lum(r, 40, 40))
	// the grid draws inside the box
	grid := lum(r, 120, 40)
	require.NotEqual(t, lum(r, 40, 40), grid)
}

func TestNormalDraw(t *testing.T) {
	kit.SetScale(1)
	r := drawRig(160, 160)
	n := NewNormal()
	n.X, n.Y, n.W, n.H = 20, 20, 100, 100
	n.Draw(testRD)

	cx, cy, rad := normalGeom(n)
	center := lum(r, int(cx), int(cy))
	require.Greater(t, center, 500)
	rim := lum(r, int(cx), int(cy-rad-1))
	require.Less(t, rim, 150)
	require.Greater(t, center, rim)
}

func TestHistogramDraw(t *testing.T) {
	kit.SetScale(1)
	r := drawRig(240, 140)
	h := NewHistogram()
	h.X, h.Y, h.W, h.H = 10, 10, 200, 100
	HistogramSet(h, []float32{0, 1, 0.5}, 3, 1)
	h.Draw(testRD)

	// the middle bin is the peak: bright at the top, dark above the
	// left segment
	peak := lum(r, 110, 13)
	backTop := lum(r, 14, 13)
	require.Greater(t, peak, 100)
	require.Less(t, backTop, 110)
	require.Greater(t, peak, backTop+50)

	// three channels tint the left/middle/right peaks
	r3 := drawRig(240, 140)
	h3 := NewHistogram()
	h3.X, h3.Y, h3.W, h3.H = 10, 10, 200, 100
	HistogramSet(h3, []float32{
		1, 0, 0,
		0, 1, 0,
		0, 0, 1,
	}, 3, 3)
	h3.Draw(testRD)
	leftPeak := pixel(r3, 14, 16)
	rightPeak := pixel(r3, 205, 20)
	require.Greater(t, int((leftPeak>>16)&0xff), int(leftPeak&0xff)+20)
	require.Greater(t, int(rightPeak&0xff), int((rightPeak>>16)&0xff)+20)
}

func TestColorEditorMeasures(t *testing.T) {
	kit.SetScale(1)
	u := testRD.Unit()
	ramp := NewRamp()
	require.Equal(t, kit.RoleGroup, ramp.Meta.A11yRole)
	w, h := kit.Natural(ramp, testRD)
	require.Equal(t, 6*u, w)
	require.Equal(t, int(math.Round(1.6*float64(u))), h)

	curve := NewCurve()
	require.Equal(t, kit.RoleGroup, curve.Meta.A11yRole)
	w, h = kit.Natural(curve, testRD)
	require.Equal(t, 6*u, w)
	require.Equal(t, 8*u, h)

	normal := NewNormal()
	require.Equal(t, kit.RoleGroup, normal.Meta.A11yRole)
	w, h = kit.Natural(normal, testRD)
	require.Equal(t, 4*u, w)
	require.Equal(t, 4*u, h)

	hist := NewHistogram()
	require.Equal(t, kit.RoleImage, hist.Meta.A11yRole)
	w, h = kit.Natural(hist, testRD)
	require.Equal(t, 6*u, w)
	require.Equal(t, 5*u, h)
}

var testRD = kit.NewRenderer()

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func TestCurveAddPointKeepsCurveShape(t *testing.T) {
	kit.SetScale(1)
	addAt := func(t *testing.T, pts [][2]float32, fx float32) (float32, float32) {
		curve := NewCurve()
		curve.X, curve.Y, curve.W, curve.H = 20, 20, 200, 200
		CurveSet(curve, 0, pts, len(pts))
		want := CurveEvaluate(curve, 0, fx)
		y := 20 + int((1-want)*200+0.5)
		require.Equal(t, 1, curve.Press(&kit.InputEvent{X: 20 + int(fx*200), Y: y}))
		require.Equal(t, len(pts)+1, CurveCount(curve, 0))
		xy, _ := CurveGet(curve, 0, len(pts))
		require.InDelta(t, fx, xy[0], 1e-6)

		return xy[1], want
	}
	t.Run("identity", func(t *testing.T) {
		got, _ := addAt(t, [][2]float32{{0, 0}, {1, 1}}, 0.5)
		require.InDelta(t, 0.5, got, 1e-6)
	})
	t.Run("nonlinear", func(t *testing.T) {
		got, want := addAt(t, [][2]float32{{0, 0}, {0.5, 0.9}, {1, 1}}, 0.25)
		require.InDelta(t, want, got, 1e-6)
		require.Greater(t, got, float32(0.2))
	})
}

func TestCurveSetClampsCountToPoints(t *testing.T) {
	curve := NewCurve()
	CurveSet(curve, 0, [][2]float32{{0, 0.25}}, 5)
	require.Equal(t, 1, CurveCount(curve, 0))
	CurveSet(curve, 0, nil, 3)
	require.Equal(t, 0, CurveCount(curve, 0))
	CurveSet(curve, 0, [][2]float32{{0, 0}, {1, 1}}, 2)
	require.Equal(t, 2, CurveCount(curve, 0))
}
