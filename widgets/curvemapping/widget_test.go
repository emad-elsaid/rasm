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

const maxChannels = 4 // the toolkit curve capacity

func TestCurveMapping_Init(t *testing.T) {
	t.Run("fixed toolbar", func(t *testing.T) {
		w := rasm.Init(&CurveMapping{Channels: []string{"R", "G"}})
		dest := rasm.Init(&column.Column{})

		require.False(t, w.tools.Move(&w.reset, 0))
		require.False(t, dest.Add(&w.reset))
		require.False(t, dest.Add(&w.selector))
	})

	t.Run("mounted graph keeps its height", func(t *testing.T) {
		w := &CurveMapping{HeightUnits: 4}
		s := coretest.New(w.Child(1), 400, 320)

		defer s.Close()

		height := w.graph.HeightUnits
		require.Panics(t, w.Init)
		require.InDelta(t, height, w.graph.HeightUnits, 0)
	})

	t.Run("adopt a graph with a channel selected", func(t *testing.T) {
		w := &CurveMapping{Channels: []string{"R", "G", "B"}}
		root := &column.Column{Content: []rasm.Widget{&w.graph}}
		s := coretest.New(root, 400, 320)

		defer s.Close()

		s.Frame()
		w.graph.SetChannelCount(3)
		w.graph.SetChannel(2)
		root.Remove(&w.graph)
		require.True(t, root.Add(w))
		s.Frame()
		require.Equal(t, "B", CurveChannel(w))

		s.Click(w.selector.Box().X+5, w.selector.Box().Y+5, 0)
		s.Click(w.graph.Box().X+w.graph.Box().W/2, w.graph.Box().Y+w.graph.Box().H/2, 0)
		require.Len(t, CurvePointsFor(w, "R"), 3)
		requirePoints(t, fallbackCurvePoints(), CurvePointsFor(w, "B"))

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "B", CurveChannel(w))
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "R", CurveChannel(w))
	})
}

func TestCurveMapping_InvalidateContent(t *testing.T) {
	w := &CurveMapping{}
	s := coretest.New(w, 400, 320)

	defer s.Close()

	s.Frame()

	w.Channels = []string{"R", "G", "B", "A", "Extra"}
	w.Redraw()
	SetCurveChannel(w, "B")
	s.Frame()
	require.Equal(t, "B", CurveChannel(w))
	require.Equal(t, []string{"R", "G", "B", "A"}, CurveChannels(w))
	require.Equal(t, CurveChannels(w), w.selector.Items)
	require.True(t, w.selector.Visible())

	s.Click(w.selector.Box().X+w.selector.Box().W-5, w.selector.Box().Y+5, 0)
	require.Equal(t, "A", CurveChannel(w))
	s.Click(w.graph.Box().X+w.graph.Box().W/2, w.graph.Box().Y+w.graph.Box().H/2, 0)
	require.Len(t, CurvePointsFor(w, "A"), 3)

	w.Channels[3] = "Alpha"
	w.Redraw()
	s.Frame()
	require.Equal(t, "Alpha", w.selector.ItemText(3))
	require.Equal(t, "Alpha", CurveChannel(w))

	w.Channels = nil

	s.Ctx.Redraw()
	requirePoints(t, fallbackCurvePoints(), CurvePoints(w))
	s.Frame()
	require.False(t, w.selector.Visible())
	require.Equal(t, "C", CurveChannel(w))
}

func TestCurveMapping_Layout(t *testing.T) {
	w := &CurveMapping{}
	s := coretest.New(&column.Column{Content: []rasm.Widget{w}}, 320, 480)

	defer s.Close()

	s.Frame()

	unit := s.Ctx.RD.LayoutUnit()

	w.HeightUnits = 10
	w.Redraw()
	s.Frame()
	require.InDelta(t, 10*unit, w.graph.Box().LayoutRect.H(), 1e-6)

	w.SetHeight(4)
	s.Frame()
	require.InDelta(t, 4*unit, w.graph.Box().LayoutRect.H(), 1e-6)

	w.SetHeight(0)
	s.Frame()
	require.InDelta(t, 8*unit, w.graph.Box().LayoutRect.H(), 1e-6)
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

	ctx.Press(graph.Box().X+graph.Box().W/2, graph.Box().Y+graph.Box().H/2, 0)
	require.Greater(t, calls, before)
	require.Equal(t, "G", gotChannel)
	require.Len(t, gotPoints, 3)
	CurveRemoveSelected(curve)
	require.Greater(t, calls, before)
}

func TestCurveChannel(t *testing.T) {
	t.Run("undo a channel removed from the selector", func(t *testing.T) {
		rgb := []string{"R", "G", "B"}
		w := &CurveMapping{Channels: rgb}
		s := coretest.New(w, 400, 320)

		defer s.Close()

		s.Frame()

		selector := &w.selector
		s.Click(selector.Box().X+selector.Box().W-5, selector.Box().Y+5, 0)
		require.Equal(t, "B", CurveChannel(w))
		s.Click(selector.Box().X+5, selector.Box().Y+5, 0)
		require.Equal(t, "R", CurveChannel(w))

		w.Channels = rgb[:2]
		w.Redraw()
		s.Frame()
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "G", CurveChannel(w))
		require.Equal(t, "G", selector.ItemText(int(selector.Value)))

		w.Channels = rgb
		w.Redraw()
		s.Frame()
		s.Click(selector.Box().X+selector.Box().W-5, selector.Box().Y+5, 0)
		s.Click(w.graph.Box().X+w.graph.Box().W/2, w.graph.Box().Y+w.graph.Box().H/2, 0)
		require.Len(t, CurvePointsFor(w, "B"), 3)
		requirePoints(t, fallbackCurvePoints(), CurvePointsFor(w, "G"))

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "G", CurveChannel(w))
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", CurveChannel(w))
	})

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

			require.Same(t, &curve.selector, curve.Child(0).Child(0))
			require.Same(t, &curve.reset, curve.Child(0).Child(1))
			require.Equal(t, n > 1, curve.selector.Visible())
			require.Equal(t, want, curve.selector.Items)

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

func requirePoints(t *testing.T, want, got []CurvePoint) {
	t.Helper()
	require.Len(t, got, len(want))

	for i := range want {
		require.InDelta(t, want[i].X, got[i].X, 1e-6)
		require.InDelta(t, want[i].Y, got[i].Y, 1e-6)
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
