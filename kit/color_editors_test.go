// Tests for the color ramp, curve mapping, normal ball and histogram:
// evaluation, stops, channels, hit tests, property round-trips and
// pixels of each class.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func lum(r *gpu.Raster, x, y int) int {
	p := pixel(r, x, y)
	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func TestRampDefaultsAndEvaluate(t *testing.T) {
	SetScale(1)
	ramp := NewNode("ramp")
	require.NotNil(t, ramp)
	require.Equal(t, "ramp", ramp.Type())
	require.Equal(t, 2, RampCount(ramp))
	require.Equal(t, 0, RampActive(ramp))

	var pos float32
	var c [4]float32
	RampGet(ramp, 0, &pos, &c)
	require.InDelta(t, 0, pos, 0)
	require.Equal(t, [4]float32{0, 0, 0, 1}, c)
	RampGet(ramp, 1, &pos, &c)
	require.InDelta(t, 1, pos, 0)
	require.Equal(t, [4]float32{1, 1, 1, 1}, c)

	var out [4]float32
	RampEvaluate(ramp, 0, &out)
	require.Equal(t, [4]float32{0, 0, 0, 1}, out)
	RampEvaluate(ramp, 0.5, &out)
	require.InDelta(t, 0.5, out[0], 1e-6)
	require.InDelta(t, 0.5, out[1], 1e-6)
	RampEvaluate(ramp, 1, &out)
	require.Equal(t, [4]float32{1, 1, 1, 1}, out)
	// before the first and after the last stop: clamped
	RampEvaluate(ramp, -2, &out)
	require.Equal(t, [4]float32{0, 0, 0, 1}, out)
	RampEvaluate(ramp, 3, &out)
	require.Equal(t, [4]float32{1, 1, 1, 1}, out)

	// ease (smoothstep): x=0.25 -> 0.15625
	require.True(t, setPropNum(ramp, "interpolation", interpEase))
	RampEvaluate(ramp, 0.25, &out)
	require.InDelta(t, 0.15625, out[0], 1e-6)
	// constant: the left stop until the right one is reached
	require.True(t, setPropNum(ramp, "interpolation", interpConstant))
	RampEvaluate(ramp, 0.99, &out)
	require.Equal(t, [4]float32{0, 0, 0, 1}, out)
	RampEvaluate(ramp, 1, &out)
	require.Equal(t, [4]float32{0, 0, 0, 1}, out)
	RampEvaluate(ramp, 1.01, &out)
	require.Equal(t, [4]float32{1, 1, 1, 1}, out)
	require.Equal(t, interpConstant, int(getPropNum(ramp, "interpolation")))
}

func TestRampStopsAndProperties(t *testing.T) {
	SetScale(1)
	ramp := NewNode("ramp")
	pos := []float32{0.8, 0, 0.4}
	cols := [][4]float32{
		{1, 0, 0, 1}, {0, 0, 0, 1}, {1, 1, 1, 1},
	}
	RampSet(ramp, pos, cols, 3)
	require.Equal(t, 3, RampCount(ramp))
	require.Equal(t, 0, RampActive(ramp))
	// stored order is untouched; evaluation sorts
	var p float32
	var c [4]float32
	RampGet(ramp, 0, &p, &c)
	require.InDelta(t, 0.8, p, 1e-6)
	require.Equal(t, [4]float32{1, 0, 0, 1}, c)

	var out [4]float32
	RampEvaluate(ramp, 0.2, &out) // black -> white at 0.4, halfway
	require.InDelta(t, 0.5, out[0], 1e-6)
	RampEvaluate(ramp, 0.6, &out) // white -> red at 0.8, halfway
	require.InDelta(t, 1, out[0], 1e-6)
	require.InDelta(t, 0.5, out[1], 1e-6)

	// the active stop's color, clamped nowhere by the API
	RampSetActiveColor(ramp, [4]float32{0, 1, 0, 0.5})
	RampGet(ramp, 0, &p, &c)
	require.Equal(t, [4]float32{0, 1, 0, 0.5}, c)

	// active, active_pos and add
	require.True(t, setPropNum(ramp, "active", 2))
	require.Equal(t, 2, RampActive(ramp))
	require.True(t, setPropNum(ramp, "active_pos", 0.25))
	RampGet(ramp, 2, &p, &c)
	require.InDelta(t, 0.25, p, 1e-6)
	require.True(t, setPropNum(ramp, "active_pos", 2))
	RampGet(ramp, 2, &p, &c)
	require.InDelta(t, 1, p, 1e-6)
	require.True(t, setPropNum(ramp, "add", 0.5))
	require.Equal(t, 4, RampCount(ramp))
	require.Equal(t, 3, RampActive(ramp))
	require.Equal(t, 4.0, getPropNum(ramp, "count"))

	// remove the active stop
	require.True(t, setPropNum(ramp, "remove", 0))
	require.Equal(t, 3, RampCount(ramp))
	require.Equal(t, 1, RampActive(ramp)) // first after sorting (pos 0)

	// down to one stop; further removes are no-ops
	require.True(t, setPropNum(ramp, "remove", 0))
	require.True(t, setPropNum(ramp, "remove", 0))
	require.Equal(t, 1, RampCount(ramp))
	require.True(t, setPropNum(ramp, "remove", 0))
	require.Equal(t, 1, RampCount(ramp))

	// interpolation and active clamp
	require.True(t, setPropNum(ramp, "interpolation", 99))
	require.Equal(t, interpConstant, int(getPropNum(ramp, "interpolation")))
	require.True(t, setPropNum(ramp, "active", 99))
	require.Equal(t, 0, RampActive(ramp))
	require.False(t, setPropNum(ramp, "nope", 0))
}

func TestRampInteraction(t *testing.T) {
	SetScale(1)
	ramp := NewNode("ramp")
	ramp.X, ramp.Y, ramp.W, ramp.H = 10, 20, 200, 60

	// Ctrl+click adds a stop at the pointer and starts dragging it
	require.Equal(t, 1, ramp.Class.Press(ramp, &InputEvent{X: 110, Mods: Ctrl}))
	require.Equal(t, 3, RampCount(ramp))
	require.Equal(t, 2, RampActive(ramp))
	var p float32
	var c [4]float32
	RampGet(ramp, 2, &p, &c)
	require.InDelta(t, 0.5, p, 1e-6)
	require.InDelta(t, 0.5, c[0], 1e-6)

	// the pointer drags it; Ctrl snaps to tenths
	require.Equal(t, 1, ramp.Class.Drag(ramp, &InputEvent{X: 160, Mods: Ctrl}))
	RampGet(ramp, 2, &p, &c)
	require.InDelta(t, 0.8, p, 1e-6)
	require.Equal(t, 1, ramp.Class.Release(ramp, &InputEvent{}))
	require.Equal(t, -1, rampOf(ramp).drag)

	// plain press selects the nearest stop and starts a drag
	require.Equal(t, 1, ramp.Class.Press(ramp, &InputEvent{X: 12}))
	require.Equal(t, 0, RampActive(ramp))
	require.Equal(t, 0, rampOf(ramp).drag)

	// Delete removes the active stop
	require.Equal(t, 1, ramp.Class.Key(ramp, &InputEvent{Keysym: "Delete"}))
	require.Equal(t, 2, RampCount(ramp))
	// Ctrl+Delete is not a removal
	require.Zero(t, ramp.Class.Key(ramp, &InputEvent{Keysym: "Delete", Mods: Ctrl}))
	require.Equal(t, 2, RampCount(ramp))
}

func TestCurveDefaultsAndEvaluate(t *testing.T) {
	SetScale(1)
	curve := NewNode("curve")
	require.NotNil(t, curve)
	require.Equal(t, "curve", curve.Type())
	require.InDelta(t, 8, curve.HeightUnits, 0)
	for ch := 0; ch < 4; ch++ {
		require.Equal(t, 2, CurveCount(curve, ch))
	}
	var xy [2]float32
	CurveGet(curve, 0, 0, &xy)
	require.Equal(t, [2]float32{0, 0}, xy)
	CurveGet(curve, 0, 1, &xy)
	require.Equal(t, [2]float32{1, 1}, xy)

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

	// channels: set/get, channel selection, evaluation clamps the index
	require.True(t, setPropNum(curve, "channels", 3))
	require.True(t, setPropNum(curve, "channel", 2))
	require.Equal(t, 2.0, getPropNum(curve, "channel"))
	CurveSet(curve, 2, [][2]float32{{0, 1}, {1, 0}}, 2)
	require.Equal(t, 2, CurveCount(curve, 2))
	require.InDelta(t, 0, CurveEvaluate(curve, 2, 1), 1e-6)
	CurveGet(curve, 2, 0, &xy)
	require.Equal(t, [2]float32{0, 1}, xy)
	// out-of-range channels clamp to 3
	require.Equal(t, CurveCount(curve, 3), CurveCount(curve, 7))
	require.False(t, setPropNum(curve, "nope", 0))
}

func TestCurveInteractionAndHitTests(t *testing.T) {
	SetScale(1)
	curve := NewNode("curve")
	curve.X, curve.Y, curve.W, curve.H = 20, 20, 200, 200

	// a click on the identity curve adds a point there
	require.Equal(t, 1, curve.Class.Press(curve, &InputEvent{X: 120, Y: 120}))
	require.Equal(t, 3, CurveCount(curve, 0))
	require.Equal(t, 2.0, getPropNum(curve, "selected"))
	require.Equal(t, 2, curveOf(curve).drag)

	// dragging moves it; Ctrl snaps to the 1/8 grid
	require.Equal(t, 1, curve.Class.Drag(curve, &InputEvent{X: 70, Y: 170, Mods: Ctrl}))
	var xy [2]float32
	CurveGet(curve, 0, 2, &xy)
	require.InDelta(t, 0.25, xy[0], 1e-6)
	require.InDelta(t, 0.25, xy[1], 1e-6)
	require.Equal(t, 1, curve.Class.Release(curve, &InputEvent{}))
	require.Equal(t, 2.0, getPropNum(curve, "selected")) // selection survives the release
	require.Equal(t, -1, curveOf(curve).drag)

	// pressing an existing point selects it (hit test), Delete removes it
	require.Equal(t, 1, curve.Class.Press(curve, &InputEvent{X: 70, Y: 170}))
	require.Equal(t, 2.0, getPropNum(curve, "selected"))
	require.Equal(t, 1, curve.Class.Key(curve, &InputEvent{Keysym: "Delete"}))
	require.Equal(t, 2, CurveCount(curve, 0))
	// the two ends cannot be removed
	require.Equal(t, 2, CurveCount(curve, 0))
	require.True(t, setPropNum(curve, "remove_selected", 0))
	require.Equal(t, 2, CurveCount(curve, 0))

	// Ctrl+click off the curve adds at the pointer
	require.Equal(t, 1, curve.Class.Press(curve, &InputEvent{X: 170, Y: 40, Mods: Ctrl}))
	require.Equal(t, 3, CurveCount(curve, 0))
	CurveGet(curve, 0, 2, &xy)
	require.InDelta(t, 0.75, xy[0], 1e-6)
	require.InDelta(t, 0.9, xy[1], 1e-6)
}

func TestNormalMappingRoundTrip(t *testing.T) {
	SetScale(1)
	n := NewNode("normal")
	require.NotNil(t, n)
	require.Equal(t, "normal", n.Type())
	require.InDelta(t, 4, n.HeightUnits, 0)
	n.X, n.Y, n.W, n.H = 20, 20, 100, 100
	cx, cy, r := normalGeom(n)

	// center points at the viewer
	require.Equal(t, 1, n.Class.Press(n, &InputEvent{X: int(cx), Y: int(cy)}))
	require.InDelta(t, 0, n.Color[0], 1e-6)
	require.InDelta(t, 0, n.Color[1], 1e-6)
	require.InDelta(t, 1, n.Color[2], 1e-6)
	require.InDelta(t, 1, n.Color[3], 1e-6)

	// right edge: +X, z = 0; top edge: +Y
	require.Equal(t, 1, n.Class.Drag(n, &InputEvent{X: int(cx + r), Y: int(cy)}))
	require.InDelta(t, 1, n.Color[0], 1e-6)
	require.InDelta(t, 0, n.Color[1], 1e-6)
	require.InDelta(t, 0, n.Color[2], 1e-6)
	require.Equal(t, 1, n.Class.Drag(n, &InputEvent{X: int(cx), Y: int(cy - r)}))
	require.InDelta(t, 0, n.Color[0], 1e-6)
	require.InDelta(t, 1, n.Color[1], 1e-6)
	require.InDelta(t, 0, n.Color[2], 1e-6)

	// outside the ball clamps to the rim
	n.Class.Press(n, &InputEvent{X: int(cx + 2*r), Y: int(cy)})
	require.InDelta(t, 1, n.Color[0], 1e-6)
	require.InDelta(t, 0, n.Color[2], 1e-6)

	// a direction round-trips through the draw-space mapping
	const nx, ny = 0.25, 0.5
	n.Class.Press(n, &InputEvent{X: int(cx + nx*r), Y: int(cy - ny*r)})
	first := n.Color
	require.InDelta(t, nx, first[0], 1e-6)
	require.InDelta(t, ny, first[1], 1e-6)
	require.InDelta(t, math.Sqrt(1-nx*nx-ny*ny), first[2], 1e-6)
	n.Class.Press(n, &InputEvent{X: int(cx + first[0]*r), Y: int(cy - first[1]*r)})
	require.InDelta(t, first[0], n.Color[0], 1e-6)
	require.InDelta(t, first[1], n.Color[1], 1e-6)
	require.InDelta(t, first[2], n.Color[2], 1e-6)
}

func TestHistogramSet(t *testing.T) {
	SetScale(1)
	h := NewNode("histogram")
	require.NotNil(t, h)
	require.Equal(t, "histogram", h.Type())
	require.InDelta(t, 5, h.HeightUnits, 0)

	HistogramSet(h, []float32{0, 1, 0.5}, 3, 1)
	d := histOf(h)
	require.Equal(t, 3, d.n)
	require.Equal(t, 1, d.channels)
	require.Equal(t, []float32{0, 1, 0.5}, d.bins)

	// channels clamp to 1..3
	HistogramSet(h, []float32{0, 1, 0.5}, 3, 0)
	require.Equal(t, 1, histOf(h).channels)
	HistogramSet(h, []float32{0, 1, 0.5}, 3, 5)
	require.Equal(t, 3, histOf(h).channels)

	// a single bin still allocates one slot
	HistogramSet(h, []float32{0.25}, 1, 1)
	require.Equal(t, 1, histOf(h).n)
	require.Len(t, histOf(h).bins, 1)
}

func TestRampDraw(t *testing.T) {
	SetScale(1)
	r := drawRig(260, 120)
	ramp := NewNode("ramp")
	ramp.X, ramp.Y, ramp.W, ramp.H = 20, 10, 200, 60
	ramp.Class.Draw(testRD, ramp)

	bh := bandH()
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
	SetScale(1)
	r := drawRig(260, 220)
	curve := NewNode("curve")
	curve.X, curve.Y, curve.W, curve.H = 20, 20, 200, 160
	curve.Class.Draw(testRD, curve)

	back := RGBA(ActiveTheme().Curve.Inner)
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
	SetScale(1)
	r := drawRig(160, 160)
	n := NewNode("normal")
	n.X, n.Y, n.W, n.H = 20, 20, 100, 100
	n.Class.Draw(testRD, n)

	cx, cy, rad := normalGeom(n)
	center := lum(r, int(cx), int(cy))
	require.Greater(t, center, 500)
	rim := lum(r, int(cx), int(cy-rad-1))
	require.Less(t, rim, 150)
	require.Greater(t, center, rim)
}

func TestHistogramDraw(t *testing.T) {
	SetScale(1)
	r := drawRig(240, 140)
	h := NewNode("histogram")
	h.X, h.Y, h.W, h.H = 10, 10, 200, 100
	HistogramSet(h, []float32{0, 1, 0.5}, 3, 1)
	h.Class.Draw(testRD, h)

	// the middle bin is the peak: bright at the top, dark above the
	// left segment
	peak := lum(r, 110, 13)
	backTop := lum(r, 14, 13)
	require.Greater(t, peak, 100)
	require.Less(t, backTop, 110)
	require.Greater(t, peak, backTop+50)

	// three channels tint the left/middle/right peaks
	r3 := drawRig(240, 140)
	h3 := NewNode("histogram")
	h3.X, h3.Y, h3.W, h3.H = 10, 10, 200, 100
	HistogramSet(h3, []float32{
		1, 0, 0,
		0, 1, 0,
		0, 0, 1,
	}, 3, 3)
	h3.Class.Draw(testRD, h3)
	leftPeak := pixel(r3, 14, 16)
	rightPeak := pixel(r3, 205, 20)
	require.Greater(t, int((leftPeak>>16)&0xff), int(leftPeak&0xff)+20)
	require.Greater(t, int(rightPeak&0xff), int((rightPeak>>16)&0xff)+20)
}

func TestColorEditorMeasures(t *testing.T) {
	SetScale(1)
	u := Unit()
	ramp := NewNode("ramp")
	require.Equal(t, RoleGroup, ramp.Class.A11yRole)
	w, h := Natural(ramp, testRD)
	require.Equal(t, 6*u, w)
	require.Equal(t, int(math.Round(1.6*float64(u))), h)

	curve := NewNode("curve")
	require.Equal(t, RoleGroup, curve.Class.A11yRole)
	w, h = Natural(curve, testRD)
	require.Equal(t, 6*u, w)
	require.Equal(t, 8*u, h)

	normal := NewNode("normal")
	require.Equal(t, RoleGroup, normal.Class.A11yRole)
	w, h = Natural(normal, testRD)
	require.Equal(t, 4*u, w)
	require.Equal(t, 4*u, h)

	hist := NewNode("histogram")
	require.Equal(t, RoleImage, hist.Class.A11yRole)
	w, h = Natural(hist, testRD)
	require.Equal(t, 6*u, w)
	require.Equal(t, 5*u, h)
}
