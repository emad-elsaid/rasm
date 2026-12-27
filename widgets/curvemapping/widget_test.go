// SPDX-License-Identifier: GPL-3.0-or-later

package curvemapping

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/stretchr/testify/require"
)

func requirePoints(t *testing.T, want, got []CurvePoint) {
	t.Helper()
	require.Len(t, got, len(want))

	for i := range want {
		require.InDelta(t, want[i].X, got[i].X, 1e-6)
		require.InDelta(t, want[i].Y, got[i].Y, 1e-6)
	}
}

func TestFallbackCurvePoints(t *testing.T) {
	peak := []CurvePoint{{X: 0, Y: 0}, {X: 0.5, Y: 1}, {X: 1, Y: 0}}

	var (
		gotChannel string
		gotPoints  []CurvePoint
	)

	calls := 0
	curve := rasm.Init(&CurveMapping{
		Initial:     peak,
		Channels:    []string{"C", "R", "G"},
		HeightUnits: 10.0,
		OnChange: func(ch string, points []CurvePoint) {
			gotChannel, gotPoints = ch, points
			calls++
		},
	})
	checkCurveChannels(t, curve, peak)

	// the channel enum switches the graph channel
	selector := rasm.As[*enum.Enum](curve.ChildBase(0).Child(0))
	require.Equal(t, "enum", selector.Type())
	require.Equal(t, []string{"C", "R", "G"}, selector.Items)

	root := rasm.Init(&column.Column{Content: []rasm.Widget{curve}})
	ctx := coretest.Bind(root)

	selector.SetValue(1)
	require.Equal(t, "R", CurveChannel(curve))
	require.Equal(t, 0, calls, "switching channels does not report")

	// a point set reports the current channel
	SetCurvePoints(curve, []CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}})
	require.Equal(t, "R", gotChannel)
	requirePoints(t, []CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}, gotPoints)
	require.InDelta(t, 0.5, CurveEvaluate(curve, 0.5), 1e-6)

	// named channel set and evaluation
	SetCurvePointsFor(curve, "G", peak)
	require.InDelta(t, 0, CurveEvaluateChannel(curve, "G", 1), 1e-6)
	require.InDelta(t, 1, CurveEvaluateChannel(curve, "G", 0.5), 1e-6)

	// reset restores the identity for the current channel
	SetCurveChannel(curve, "G")
	rasm.Click(curve.Child(0).Child(1))
	requirePoints(t, fallbackCurvePoints(), CurvePointsFor(curve, "G"))
	require.Equal(t, "G", gotChannel)

	// a press on the graph adds a point and reports through the toolkit event
	ctx.Configure(300, 400)

	graph := &curve.graph
	before := calls

	ctx.Press(graph.X+graph.W/2, graph.Y+graph.H/2, 0)
	require.Greater(t, calls, before)
	require.Equal(t, "G", gotChannel)
	require.Len(t, gotPoints, 3)
	CurveRemoveSelected(curve)
	require.Greater(t, calls, before)
}

const maxChannels = 4 // the toolkit curve capacity

func TestCurveChannel(t *testing.T) {
	t.Run("large fourth channel", func(t *testing.T) {
		c := rasm.Init(&CurveMapping{Channels: []string{"C", "R", "G", "B"}})

		points := make([]CurvePoint, 65)
		for i := range points {
			points[i] = CurvePoint{X: float64(64-i) / 64, Y: float64(i) / 64}
		}

		SetCurvePointsFor(c, "B", points)
		SetCurveChannel(c, "B")
		require.InDelta(t, 1.0, CurveEvaluate(c, 0), 0)
		requirePoints(t, points, CurvePoints(c))
		requirePoints(t, fallbackCurvePoints(), CurvePointsFor(c, "C"))
	})

	for _, n := range []int{1, 4, 5, 7} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			names := []string{"A", "B", "C", "D", "E", "F", "G"}[:n]
			want := names[:min(n, maxChannels)]
			curve := rasm.Init(&CurveMapping{Channels: names})
			require.Equal(t, want, CurveChannels(curve))

			if n > 1 {
				require.Same(t, &curve.selector, curve.Child(0).Child(0))
				require.Equal(t, want, curve.selector.Items)
			} else {
				require.Same(t, &curve.reset, curve.Child(0).Child(0))
			}

			for i, ch := range want {
				pts := []CurvePoint{{X: 0, Y: float64(i) / 10}, {X: 1, Y: 1}}
				SetCurvePointsFor(curve, ch, pts)
				SetCurveChannel(curve, ch)
				require.Equal(t, ch, CurveChannel(curve))
				requirePoints(t, pts, CurvePoints(curve))
			}

			if n > maxChannels {
				SetCurveChannel(curve, names[n-1])
				require.Equal(t, want[len(want)-1], CurveChannel(curve))
				require.Nil(t, CurvePointsFor(curve, names[n-1]))
			}
		})
	}
}

func checkCurveChannels(t *testing.T, curve *CurveMapping, peak []CurvePoint) {
	t.Helper()
	require.Equal(t, "curvemapping", curve.Type())
	require.Equal(t, 2, curve.ChildCount())

	graph := &curve.graph
	require.Same(t, &curve.tools, curve.Child(0))
	require.Same(t, graph, curve.Child(1))
	require.Equal(t, "curve", graph.Type())
	require.InDelta(t, 10, graph.HeightUnits, 1e-6)
	require.Equal(t, []string{"C", "R", "G"}, CurveChannels(curve))
	require.Equal(t, "C", CurveChannel(curve))

	requirePoints(t, peak, CurvePoints(curve))

	for _, ch := range []string{"C", "R", "G"} {
		requirePoints(t, peak, CurvePointsFor(curve, ch))
	}

	require.InDelta(t, 1, CurveEvaluate(curve, 0.5), 1e-6)
}
