// SPDX-License-Identifier: GPL-3.0-or-later

package curve

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestCurveEvaluate(t *testing.T) {
	rasm.SetScale(1)
	curve := New()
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

func TestCurveCount(t *testing.T) {
	t.Run("insert past 64 points", func(t *testing.T) {
		drawRig(200, 200)
		c := New()
		c.W, c.H = 200, 200

		pts := make([][2]float32, 64)
		for i := range pts {
			pts[i][0] = float32(i) / 63
		}
		CurveSet(c, 0, pts, len(pts))
		c.Press(&rasm.InputEvent{X: 100, Y: 100, Mods: rasm.Ctrl})
		require.Equal(t, 64, c.Selected())
		c.Drag(&rasm.InputEvent{X: 100, Y: 50})
		c.Draw(testRD)
		require.Equal(t, float32(0.75), CurveEvaluate(c, 0, 0.5))
		c.RemoveSelected()
		require.Equal(t, 64, CurveCount(c, 0))
		require.Zero(t, c.Drag(&rasm.InputEvent{}))
	})

	t.Run("CurveInteractionAndHitTests", func(t *testing.T) {
		rasm.SetScale(1)
		curve := New()
		curve.X, curve.Y, curve.W, curve.H = 20, 20, 200, 200

		// a click on the identity curve adds a point there
		require.Equal(t, 1, curve.Press(&rasm.InputEvent{X: 120, Y: 120}))
		require.Equal(t, 3, CurveCount(curve, 0))
		require.Equal(t, 2, curve.Selected())
		require.Equal(t, 2, curve.data.drag)

		// dragging moves it; rasm.Ctrl snaps to the 1/8 grid
		require.Equal(t, 1, curve.Drag(&rasm.InputEvent{X: 70, Y: 170, Mods: rasm.Ctrl}))
		xy, _ := CurveGet(curve, 0, 2)
		require.InDelta(t, 0.25, xy[0], 1e-6)
		require.InDelta(t, 0.25, xy[1], 1e-6)
		require.Equal(t, 1, curve.Release(&rasm.InputEvent{}))
		require.Equal(t, 2, curve.Selected()) // selection survives the release
		require.Equal(t, -1, curve.data.drag)

		// pressing an existing point selects it (hit test), Delete removes it
		require.Equal(t, 1, curve.Press(&rasm.InputEvent{X: 70, Y: 170}))
		require.Equal(t, 2, curve.Selected())
		require.Equal(t, 1, curve.Key(&rasm.InputEvent{Keysym: "Delete"}))
		require.Equal(t, 2, CurveCount(curve, 0))
		require.Equal(t, -1, curve.Selected())

		// the two ends cannot be removed
		require.Equal(t, 1, curve.Press(&rasm.InputEvent{X: 20, Y: 220}))
		require.Equal(t, 0, curve.Selected())
		curve.RemoveSelected()
		require.Equal(t, 2, CurveCount(curve, 0))

		// rasm.Ctrl+click off the curve adds at the pointer
		require.Equal(t, 1, curve.Press(&rasm.InputEvent{X: 170, Y: 40, Mods: rasm.Ctrl}))
		require.Equal(t, 3, CurveCount(curve, 0))
		xy, _ = CurveGet(curve, 0, 2)
		require.InDelta(t, 0.75, xy[0], 1e-6)
		require.InDelta(t, 0.9, xy[1], 1e-6)
		curve.RemoveSelected()
		require.Equal(t, 2, CurveCount(curve, 0))
		require.Equal(t, -1, curve.Selected())
	})

	t.Run("CurveAddPointKeepsCurveShape", func(t *testing.T) {
		rasm.SetScale(1)
		addAt := func(t *testing.T, pts [][2]float32, fx float32) (float32, float32) {
			curve := New()
			curve.X, curve.Y, curve.W, curve.H = 20, 20, 200, 200
			CurveSet(curve, 0, pts, len(pts))
			want := CurveEvaluate(curve, 0, fx)
			y := 20 + int((1-want)*200+0.5)
			require.Equal(t, 1, curve.Press(&rasm.InputEvent{X: 20 + int(fx*200), Y: y}))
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
	})
}

func TestCurve_Draw(t *testing.T) {
	rasm.SetScale(1)
	r := drawRig(260, 220)
	curve := New()
	curve.X, curve.Y, curve.W, curve.H = 20, 20, 200, 160
	curve.Draw(testRD)

	back := rasm.RGBA(testRD.ThemeSnapshot().Curve.Inner)
	// above the identity curve is the backdrop, below it the fill
	above := pixel(r, 40, 40)
	below := pixel(r, 190, 150)
	require.InDelta(t, float64(back[0])*255, float64((above>>16)&0xff), 3)
	require.NotEqual(t, above, below)
	// The diagonal curve uses the selected fill color, black here.
	onCurve := lum(r, 120, 100)
	require.Less(t, onCurve, lum(r, 40, 40))
	// the grid draws inside the box
	grid := lum(r, 120, 40)
	require.NotEqual(t, lum(r, 40, 40), grid)
}

func TestCurveSet(t *testing.T) {
	curve := New()
	CurveSet(curve, 0, [][2]float32{{0, 0.25}}, 5)
	require.Equal(t, 1, CurveCount(curve, 0))
	CurveSet(curve, 0, nil, 3)
	require.Equal(t, 0, CurveCount(curve, 0))
	CurveSet(curve, 0, [][2]float32{{0, 0}, {1, 1}}, 2)
	require.Equal(t, 2, CurveCount(curve, 0))
}

func TestCurve_Measure(t *testing.T) {
	rasm.SetScale(1)
	u := testRD.Unit()
	curve := New()
	require.Equal(t, rasm.RoleGroup, curve.Meta.A11yRole)
	w, h := rasm.Natural(curve, testRD)
	require.Equal(t, 6*u, w)
	require.Equal(t, 8*u, h)
}

func lum(r *gpu.Raster, x, y int) int {
	p := pixel(r, x, y)

	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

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
