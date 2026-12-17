// SPDX-License-Identifier: GPL-3.0-or-later

package templates

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/coloreditors"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/stretchr/testify/require"
)

func requireStops(t *testing.T, want, got []ColorStop) {
	t.Helper()
	require.Len(t, got, len(want))

	for i := range want {
		require.InDelta(t, want[i].Pos, got[i].Pos, 1e-6)

		for c := range want[i].Color {
			require.InDelta(t, want[i].Color[c], got[i].Color[c], 1e-6)
		}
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

func TestColorRampMappingAndStops(t *testing.T) {
	red := kit.Color{1, 0, 0, 1}
	black := kit.Color{0, 0, 0, 1}
	white := kit.Color{1, 1, 1, 1}
	defaults := NewColorRamp(nil, ColorRampOpts{})
	requireStops(t, fallbackColorStops(), ColorRampStops(defaults))
	require.InDelta(t, 0.5, ColorRampEvaluate(defaults, 0.5)[0], 1e-6)
	var got []ColorStop
	ramp := NewColorRamp([]ColorStop{
		{Pos: 0.8, Color: red}, {Pos: 0, Color: black}, {Pos: 0.4, Color: white},
	}, ColorRampOpts{
		Interpolation: "Ease",
		OnChange:      func(stops []ColorStop) { got = stops },
	})
	band, pos, sw := checkRampControls(t, ramp, red, black, white)

	checkRampInterpolation(t, ramp)

	// active selection, position and color
	SetColorRampActive(ramp, 1)
	require.InDelta(t, 0, ColorRampActive(ramp).Pos, 1e-6)
	require.InDelta(t, 0, pos.Value, 1e-6)
	require.InDelta(t, 0, sw.Color[0], 1e-6)
	SetColorRampActivePos(ramp, 0.1)
	require.InDelta(t, 0.1, ColorRampActive(ramp).Pos, 1e-6)
	require.InDelta(t, 0.1, pos.Value, 1e-6)
	require.NotEmpty(t, got)
	require.InDelta(t, 0.1, got[0].Pos, 1e-6)
	green := kit.Color{0, 1, 0, 1}
	SetColorRampActiveColor(ramp, green)
	require.InDelta(t, 1, ColorRampActive(ramp).Color[1], 1e-6)
	require.InDelta(t, 1, sw.Color[1], 1e-6)

	// add halfway to the next stop; remove makes the first stop active
	ColorRampAddStop(ramp)
	require.Equal(t, 4, coloreditors.RampCount(band))
	require.InDelta(t, 0.25, ColorRampStops(ramp)[3].Pos, 1e-6)
	require.InDelta(t, 0.25, ColorRampActive(ramp).Pos, 1e-6)
	require.Len(t, got, 4)
	ColorRampRemoveStop(ramp)
	require.Equal(t, 3, coloreditors.RampCount(band))
	require.InDelta(t, 0.1, ColorRampActive(ramp).Pos, 1e-6)
	require.Len(t, got, 3)

	// SetStops replaces and reports
	SetColorRampStops(ramp, []ColorStop{{0, black}, {1, white}})
	requireStops(t, []ColorStop{{0, black}, {1, white}}, ColorRampStops(ramp))
	require.InDelta(t, 0.5, ColorRampEvaluate(ramp, 0.5)[0], 1e-6)
	require.Len(t, got, 2)
}

func TestCurveMappingMappingAndPoints(t *testing.T) {
	peak := []CurvePoint{{X: 0, Y: 0}, {X: 0.5, Y: 1}, {X: 1, Y: 0}}
	var gotChannel string
	var gotPoints []CurvePoint
	calls := 0
	curve := NewCurveMapping(peak, CurveMappingOpts{
		Channels: []string{"C", "R", "G"},
		Height:   new(10.0),
		OnChange: func(ch string, points []CurvePoint) {
			gotChannel, gotPoints = ch, points
			calls++
		},
	})
	checkCurveChannels(t, curve, peak)

	// the channel enum switches the graph channel
	enum := kit.As[*menus.Enum](curve.Kids[0].Child(0))
	require.Equal(t, "enum", enum.Type())
	require.Equal(t, []string{"C", "R", "G"}, enum.Items)
	root := kit.NewColumn(curve)
	ctx := coretest.Bind(root)
	enum.SetValue(1)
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
	CurveReset(curve)
	requirePoints(t, fallbackCurvePoints(), CurvePointsFor(curve, "G"))
	require.Equal(t, "G", gotChannel)

	// a press on the graph adds a point and reports through the kit event
	ctx.Configure(300, 400)
	graph := curve.graph
	before := calls
	ctx.Press(graph.X+graph.W/2, graph.Y+graph.H/2, 0)
	require.Greater(t, calls, before)
	require.Equal(t, "G", gotChannel)
	require.Len(t, gotPoints, 3)
	CurveRemoveSelected(curve)
	require.Greater(t, calls, before)
}

func TestEditorsHeadlessRender(t *testing.T) {
	ramp := NewColorRamp([]ColorStop{
		{Pos: 0, Color: kit.Color{0, 0, 0, 1}},
		{Pos: 1, Color: kit.Color{1, 1, 1, 1}},
	}, ColorRampOpts{})
	curve := NewCurveMapping([]CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}, CurveMappingOpts{
		Channels: []string{"C", "R", "G"},
	})
	ball := coloreditors.NewNormalBall("Normal", [3]float64{0, 0, 1}, coloreditors.NormalBallOpts{})
	hist := coloreditors.NewHistogramView([]float64{0, 0.5, 1, 0.5, 0}, coloreditors.HistogramOpts{})
	root := kit.NewColumnWith(kit.StackOpts{Padding: 4}, ramp, curve, ball, hist)
	ctx := coretest.Bind(root)
	ctx.Configure(420, 760)
	raster := gpu.NewRaster(420, 760)
	ctx.Render(raster, 420, 760, true)

	for name, n := range map[string]*kit.Base{
		"color ramp":  ramp.BaseWidget(),
		"curve":       curve.BaseWidget(),
		"normal ball": ball.BaseWidget(),
		"histogram":   hist.BaseWidget(),
	} {
		require.NotZero(t, n.W, name)
		require.NotZero(t, n.H, name)
		require.Greater(t, rectNonZero(raster, n.BaseWidget()), 0, name)
	}
}

func TestColorRampAddStopAt(t *testing.T) {
	n := NewColorRamp(nil, ColorRampOpts{})
	ColorRampAddStop(n, 0.25)
	stops := ColorRampStops(n)
	require.Len(t, stops, 3)
	found := false

	for _, st := range stops {
		if st.Pos == 0.25 {
			found = true
		}
	}
	require.True(t, found, "upstream's add_stop(pos)")
}

func TestOnKeepsEditorState(t *testing.T) {
	var got []ColorStop
	r := NewColorRamp(nil, ColorRampOpts{OnChange: func(s []ColorStop) { got = s }})
	kit.On(r, kit.Handlers{Click: func() {}})
	ColorRampAddStop(r)
	require.Len(t, got, 3, "the ramp still reports after On")
}

func TestColorRampUnknownInterpolationNoOp(t *testing.T) {
	r := NewColorRamp(nil, ColorRampOpts{Interpolation: "Ease"})
	SetColorRampInterpolation(r, "Ease2")
	require.Equal(t, "Ease", ColorRampInterpolation(r))
}

const maxKitChannels = 4 // the kit curve capacity

func TestCurveMappingChannelCap(t *testing.T) {
	for _, n := range []int{1, 4, 5, 7} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			names := []string{"A", "B", "C", "D", "E", "F", "G"}[:n]
			want := names[:min(n, maxKitChannels)]
			curve := NewCurveMapping(nil, CurveMappingOpts{Channels: names})
			require.Equal(t, want, CurveChannels(curve))
			if n > 1 {
				require.Equal(t, want, kit.As[*menus.Enum](curve.Kids[0].Child(0)).Items)
			}

			for i, ch := range want {
				pts := []CurvePoint{{X: 0, Y: float64(i) / 10}, {X: 1, Y: 1}}
				SetCurvePointsFor(curve, ch, pts)
				SetCurveChannel(curve, ch)
				require.Equal(t, ch, CurveChannel(curve))
				requirePoints(t, pts, CurvePoints(curve))
			}
			if n > maxKitChannels {
				SetCurveChannel(curve, names[n-1])
				require.Equal(t, want[len(want)-1], CurveChannel(curve))
				require.Nil(t, CurvePointsFor(curve, names[n-1]))
			}
		})
	}
}

func checkRampInterpolation(t *testing.T, ramp *ColorRamp) {
	t.Helper()
	// alternative interpolation evaluates as the kit's ease curve
	out := ColorRampEvaluate(ramp, 0.2)
	require.InDelta(t, 0.5, out[0], 1e-6)
	SetColorRampInterpolation(ramp, "Constant")
	require.Equal(t, "Constant", ColorRampInterpolation(ramp))
	require.InDelta(t, 0, ColorRampEvaluate(ramp, 0.2)[0], 1e-6)
	require.InDelta(t, 1, ColorRampEvaluate(ramp, 0.5)[0], 1e-6)
	SetColorRampInterpolation(ramp, "Linear")
}

func checkRampControls(t *testing.T, ramp *ColorRamp, red, black, white kit.Color) (
	*coloreditors.Ramp, *number.Number, *colorpicker.Swatch,
) {
	t.Helper()
	require.Equal(t, "column", ramp.Type())
	require.Len(t, ramp.Kids, 3)
	band := ramp.band
	require.NotNil(t, band)
	require.Equal(t, "ramp", band.Type())
	require.Equal(t, 3, coloreditors.RampCount(band))
	require.Equal(t, 0, coloreditors.RampActive(band))
	require.Equal(t, "Ease", ColorRampInterpolation(ramp))
	requireStops(t, []ColorStop{{0.8, red}, {0, black}, {0.4, white}}, ColorRampStops(ramp))
	requireStops(t, []ColorStop{{0, black}, {0.4, white}, {0.8, red}}, ColorRampSortedStops(ramp))

	// the active stop is mirrored into the Pos field and the swatch
	pos := ramp.position
	sw := ramp.swatch
	require.NotNil(t, pos)
	require.NotNil(t, sw)
	require.InDelta(t, 0.8, pos.Value, 1e-6)
	require.InDelta(t, 1, sw.Color[0], 1e-6)
	require.InDelta(t, 0, sw.Color[1], 1e-6)

	return band, pos, sw
}

func TestColorRampControlEvents(t *testing.T) {
	var got []ColorStop
	ramp := NewColorRamp(nil, ColorRampOpts{OnChange: func(stops []ColorStop) { got = stops }})
	band, pos, sw := ramp.band, ramp.position, ramp.swatch

	// the band's own change reports and re-syncs the controls
	root := kit.NewColumn(ramp)
	coretest.Bind(root)
	coloreditors.RampAddStopAt(band, 0.75)
	require.Equal(t, 3, coloreditors.RampCount(band))
	require.InDelta(t, 0.75, ramp.position.Value, 1e-6)
	require.Len(t, got, 3)
	require.InDelta(t, 0.75, got[1].Pos, 1e-6)

	// the Pos field moves and reports the active stop
	pos.SetValue(0.3)
	require.InDelta(t, 0.3, ColorRampActive(ramp).Pos, 1e-6)
	require.InDelta(t, 0.3, got[1].Pos, 1e-6)

	// the swatch recolors and reports the active stop
	sw.SetValueColor([4]float32{0, 1, 0, 1})
	require.InDelta(t, 1, ColorRampActive(ramp).Color[1], 1e-6)
	require.InDelta(t, 1, got[1].Color[1], 1e-6)
}

func checkCurveChannels(t *testing.T, curve *CurveMapping, peak []CurvePoint) {
	t.Helper()
	require.Equal(t, "column", curve.Type())
	require.Len(t, curve.Kids, 2)
	graph := curve.graph
	require.NotNil(t, graph)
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
