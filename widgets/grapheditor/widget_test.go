// SPDX-License-Identifier: GPL-3.0-or-later

package grapheditor_test

import (
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/grapheditor"
	"github.com/stretchr/testify/require"
)

func point(x, y float64) grapheditor.Point {
	return grapheditor.Point{Time: x, Value: y}
}

func mount(t *testing.T, w *grapheditor.GraphEditor) (*grapheditor.GraphEditor, *rasm.Context) {
	t.Helper()

	w.Init()
	w.SetView(point(0, -5), point(20, 5))
	w.SetKeys([]grapheditor.Keyframe{
		{Point: point(4, -2), Out: point(3, 1)},
		{Point: point(16, 2), In: point(-3, -1)},
	})

	ctx := coretest.Bind(w)
	t.Cleanup(ctx.Free)

	_, drawErr := ctx.Render(gpu.NewRaster(600, 300), 600, 300, true)
	require.NoError(t, drawErr)

	return w, ctx
}

func pixels(w *grapheditor.GraphEditor, p grapheditor.Point) (px, py int) {
	x, y := w.Position(p)

	return int(math.Round(float64(x))), int(math.Round(float64(y)))
}

func TestGraphEditor_Drag(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to grapheditor.Point
		index    int
		want     grapheditor.Keyframe
	}{
		{"key translates outgoing arm", point(4, -2), point(8.2, 1.18), 0, grapheditor.Keyframe{Point: point(8, 1), Out: point(3, 1)}},
		{"outgoing arm only", point(7, -1), point(9.3, -3.55), 0, grapheditor.Keyframe{Point: point(4, -2), Out: point(5, -1.5)}},
		{"incoming arm only", point(13, 1), point(11.1, 3.04), 1, grapheditor.Keyframe{Point: point(16, 2), In: point(-5, 1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var changes []grapheditor.Keyframe

			w, ctx := mount(
				t,
				&grapheditor.GraphEditor{Snap: point(1, 0.5), OnChange: func(i int, k grapheditor.Keyframe) {
					require.Equal(t, tc.index, i)

					changes = append(changes, k)
				}},
			)
			before := w.Keys()
			x, y := pixels(w, tc.from)
			tx, ty := pixels(w, tc.to)

			ctx.Press(x, y, 0)
			ctx.Motion(tx, ty, 0)
			ctx.Release(tx, ty, 0)
			ctx.Motion(x, y, 0)

			_, drawErr := ctx.Render(gpu.NewRaster(600, 300), 600, 300, true)
			require.NoError(t, drawErr)
			require.Equal(t, tc.index, w.Selected())
			require.Equal(t, []grapheditor.Keyframe{tc.want}, changes)
			require.Equal(t, tc.want, w.Keys()[tc.index])
			require.Equal(t, before[1-tc.index], w.Keys()[1-tc.index])
			require.NotEqual(t, before[tc.index], w.Keys()[tc.index])
		})
	}

	t.Run("pull out a collapsed tangent", func(t *testing.T) {
		w, ctx := mount(t, &grapheditor.GraphEditor{Snap: point(1, 1)})
		w.SetKeys([]grapheditor.Keyframe{{Point: point(4, -2)}, {Point: point(16, 2)}})

		x, y := pixels(w, point(4, -2))
		tx, ty := pixels(w, point(7, 1))

		ctx.Press(x, y, input.Ctrl)
		ctx.Motion((x+tx)/2, (y+ty)/2, input.Ctrl)
		ctx.Release(tx, ty, input.Ctrl)
		require.Equal(t, point(7, 1), w.Segment(0)[1])
	})

	for _, tc := range []struct {
		name string
		sign float64
	}{
		{"snap against next key", 1},
		{"snap against previous key", -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, ctx := mount(t, &grapheditor.GraphEditor{Snap: point(0.1, 0)})
			w.SetView(point(-1, -1), point(1, 1))
			w.SetKeys([]grapheditor.Keyframe{{}, {Time: tc.sign * 0.6}})

			drag := func(from, to float64) {
				x, y := pixels(w, point(tc.sign*from, 0))
				tx, ty := pixels(w, point(tc.sign*to, 0))

				ctx.Press(x, y, 0)
				ctx.Motion(tx, ty, 0)
				ctx.Release(tx, ty, 0)
			}
			drag(0.6, 0.3)
			require.InDelta(t, tc.sign*0.30000000000000004, w.Keys()[w.Selected()].Time, 0)
			drag(0, 0.3)

			keys := w.Keys()

			require.Less(t, keys[0].Time, keys[1].Time)
			require.InDelta(t, tc.sign*0.2, keys[w.Selected()].Time, 0)
		})
	}

	for _, path := range []bool{false, true} {
		name := "graph preserves time order"
		if path {
			name = "path crosses in time"
		}

		t.Run(name, func(t *testing.T) {
			w, ctx := mount(t, &grapheditor.GraphEditor{Path: path, Snap: point(1, 1)})
			x, y := pixels(w, point(4, -2))
			tx, ty := pixels(w, point(18, -2))

			ctx.Press(x, y, 0)
			ctx.Motion(tx, ty, 0)
			ctx.Release(tx, ty, 0)

			s := w.Segment(0)
			if path {
				require.Equal(t, point(18, -2), s[0])
				require.Equal(t, point(21, -1), s[1])

				return
			}

			require.InDelta(t, 15.0, s[0].Time, 0)
			require.Less(t, s[0].Time, s[3].Time)
			require.InDelta(t, s[3].Time, s[1].Time, 0)
			require.InDelta(t, s[0].Time, s[2].Time, 0)
		})
	}
}

func TestGraphEditor_Wheel(t *testing.T) {
	w, ctx := mount(t, &grapheditor.GraphEditor{})
	before := w.Keys()
	p := w.At(180, 75)

	ctx.Wheel(180, 75, 1, 0)

	lo, hi := w.View()
	require.InDelta(t, 16, hi.Time-lo.Time, 1e-8)
	require.InDelta(t, 8, hi.Value-lo.Value, 1e-8)
	require.InDelta(t, p.Time, w.At(180, 75).Time, 1e-8)
	require.InDelta(t, p.Value, w.At(180, 75).Value, 1e-8)

	ctx.Press(180, 75, 0)
	ctx.Motion(200, 85, 0)
	ctx.Motion(240, 100, 0)
	ctx.Release(240, 100, 0)
	require.InDelta(t, p.Time, w.At(240, 100).Time, 1e-8)
	require.InDelta(t, p.Value, w.At(240, 100).Value, 1e-8)
	require.Equal(t, before, w.Keys())
}
