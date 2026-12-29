// SPDX-License-Identifier: GPL-3.0-or-later

package curve

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestEvaluate(t *testing.T) {
	curve := rasm.Init(&Curve{})
	require.NotNil(t, curve)
	require.Equal(t, "curve", curve.Type())
	require.InDelta(t, 8, curve.HeightUnits, 0)

	for ch := range 4 {
		require.Equal(t, 2, Count(curve, ch))
	}

	xy, ok := Get(curve, -1, 0)
	require.True(t, ok)
	require.Equal(t, [2]float32{0, 0}, xy)

	xy, ok = Get(curve, 4, 1)
	require.True(t, ok)
	require.Equal(t, [2]float32{1, 1}, xy)

	_, ok = Get(curve, 0, -1)
	require.False(t, ok)

	_, ok = Get(curve, 0, 2)
	require.False(t, ok)

	// identity, with clamped ends
	require.InDelta(t, 0.5, Evaluate(curve, 0, 0.5), 1e-6)
	require.InDelta(t, 0, Evaluate(curve, 0, -1), 1e-6)
	require.InDelta(t, 1, Evaluate(curve, 0, 2), 1e-6)

	// a peak: the middle point is hit exactly, values stay in [0,1]
	pts := [][2]float32{{0, 0}, {0.5, 1}, {1, 0}}
	Set(curve, 0, pts, 3)
	require.Equal(t, 3, Count(curve, 0))
	require.InDelta(t, 1, Evaluate(curve, 0, 0.5), 1e-6)

	for _, x := range []float32{0.1, 0.25, 0.4, 0.6, 0.75, 0.9} {
		v := Evaluate(curve, 0, x)
		require.GreaterOrEqual(t, v, float32(0))
		require.LessOrEqual(t, v, float32(1))
	}

	// a flat run stays flat (monotone tangents zero on level segments)
	Set(curve, 0, [][2]float32{{0, 0.5}, {0.5, 0.5}, {1, 0.5}}, 3)

	for _, x := range []float32{0.1, 0.4, 0.6, 0.9} {
		require.InDelta(t, 0.5, Evaluate(curve, 0, x), 1e-6)
	}

	checkCurveChannels(t, curve)
}

func TestCount(t *testing.T) {
	t.Run("insert past 64 points", func(t *testing.T) {
		rd := rasm.NewRenderer()
		coretest.Frame(rd, 200, 200)

		c := rasm.Init(&Curve{})

		rasm.Layout(c, rd, rasm.Tight(200, 200)).At(rd, 0, 0)

		pts := make([][2]float32, 64)
		for i := range pts {
			pts[i][0] = float32(i) / 63
		}

		Set(c, 0, pts, len(pts))
		c.Press(&input.Event{X: 100, Y: 100, Mods: input.Ctrl})
		require.Equal(t, 64, c.Selected())
		c.Drag(&input.Event{X: 100, Y: 50})

		rd.Bounds = c.Box()
		c.Draw(rd)
		require.InDelta(t, float32(0.75), Evaluate(c, 0, 0.5), 0)
		c.RemoveSelected()
		require.Equal(t, 64, Count(c, 0))
		require.Zero(t, c.Drag(&input.Event{}))
	})

	t.Run("CurveInteractionAndHitTests", func(t *testing.T) {
		curve := rasm.Init(&Curve{})

		rd := rasm.RendererOf(curve)
		rasm.Layout(curve, rd, rasm.Tight(200, 200)).At(rd, 20, 20)

		// a click on the identity curve adds a point there
		require.Equal(t, 1, curve.Press(&input.Event{X: 120, Y: 120}))
		require.Equal(t, 3, Count(curve, 0))
		require.Equal(t, 2, curve.Selected())
		require.Equal(t, 2, curve.data.drag)

		// dragging moves it; input.Ctrl snaps to the 1/8 grid
		require.Equal(t, 1, curve.Drag(&input.Event{X: 70, Y: 170, Mods: input.Ctrl}))

		xy, _ := Get(curve, 0, 2)
		require.InDelta(t, 0.25, xy[0], 1e-6)
		require.InDelta(t, 0.25, xy[1], 1e-6)
		require.Equal(t, 1, curve.Release(&input.Event{}))
		require.Equal(t, 2, curve.Selected()) // selection survives the release
		require.Equal(t, -1, curve.data.drag)

		// pressing an existing point selects it (hit test), Delete removes it
		require.Equal(t, 1, curve.Press(&input.Event{X: 70, Y: 170}))
		require.Equal(t, 2, curve.Selected())
		require.Equal(t, 1, curve.Key(&input.Event{Keysym: "Delete"}))
		require.Equal(t, 2, Count(curve, 0))
		require.Equal(t, -1, curve.Selected())

		// the two ends cannot be removed
		require.Equal(t, 1, curve.Press(&input.Event{X: 20, Y: 220}))
		require.Equal(t, 0, curve.Selected())
		curve.RemoveSelected()
		require.Equal(t, 2, Count(curve, 0))

		// input.Ctrl+click off the curve adds at the pointer
		require.Equal(t, 1, curve.Press(&input.Event{X: 170, Y: 40, Mods: input.Ctrl}))
		require.Equal(t, 3, Count(curve, 0))

		xy, _ = Get(curve, 0, 2)
		require.InDelta(t, 0.75, xy[0], 1e-6)
		require.InDelta(t, 0.9, xy[1], 1e-6)
		curve.RemoveSelected()
		require.Equal(t, 2, Count(curve, 0))
		require.Equal(t, -1, curve.Selected())
	})

	t.Run("CurveAddPointKeepsCurveShape", func(t *testing.T) {
		addAt := func(t *testing.T, pts [][2]float32, fx float32) (float32, float32) {
			t.Helper()

			curve := rasm.Init(&Curve{})

			rd := rasm.RendererOf(curve)
			rasm.Layout(curve, rd, rasm.Tight(200, 200)).At(rd, 20, 20)
			Set(curve, 0, pts, len(pts))

			want := Evaluate(curve, 0, fx)
			y := 20 + int((1-want)*200+0.5)
			require.Equal(t, 1, curve.Press(&input.Event{X: 20 + int(fx*200), Y: y}))
			require.Equal(t, len(pts)+1, Count(curve, 0))

			xy, _ := Get(curve, 0, len(pts))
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
	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 260, 220)
	curve := rasm.Init(&Curve{})

	rasm.Layout(curve, rd, rasm.Tight(200, 160)).At(rd, 20, 20)

	rd.Bounds = curve.Box()
	curve.Draw(rd)

	back := colors.RGBA(rd.ThemeSnapshot().Curve.Inner)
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

func TestSet(t *testing.T) {
	curve := rasm.Init(&Curve{})
	Set(curve, 0, [][2]float32{{0, 0.25}}, 5)
	require.Equal(t, 1, Count(curve, 0))
	Set(curve, 0, nil, 3)
	require.Equal(t, 0, Count(curve, 0))
	Set(curve, 0, [][2]float32{{0, 0}, {1, 1}}, 2)
	require.Equal(t, 2, Count(curve, 0))
}

func TestCurve_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	u := rd.Unit()
	curve := rasm.Init(&Curve{})
	require.Equal(t, a11y.RoleGroup, curve.Meta.A11yRole)

	w, h := rasm.Layout(curve, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, 6*u, w, 0)
	require.InDelta(t, 8*u, h, 0)
}

func checkCurveChannels(t *testing.T, curve *Curve) {
	t.Helper()
	curve.SetChannelCount(3)
	curve.SetChannel(99)
	require.Equal(t, 2, curve.Channel())
	Set(curve, 2, [][2]float32{{0, 1}, {1, 0}}, 2)
	require.Equal(t, 2, Count(curve, 2))
	require.InDelta(t, 0, Evaluate(curve, 2, 1), 1e-6)

	xy, _ := Get(curve, 2, 0)
	require.Equal(t, [2]float32{0, 1}, xy)
	// out-of-range channels clamp to 3
	require.Equal(t, Count(curve, 3), Count(curve, 7))
}

func lum(r *gpu.Raster, x, y int) int {
	p := pixel(r, x, y)

	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
