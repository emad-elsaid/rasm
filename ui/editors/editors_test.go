// Tests for ColorRamp, CurveMapping, NormalBall and Histogram: option and
// property mapping, the callback paths, stop/point round trips,
// evaluation and a headless render of each component.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package editors

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/bui-go/ui/core/coretest"

	. "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/coloreditors"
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
	red := Color{1, 0, 0, 1}
	black := Color{0, 0, 0, 1}
	white := Color{1, 1, 1, 1}
	defaults := ColorRamp(nil, ColorRampOpts{})
	requireStops(t, fallbackColorStops(), ColorRampStops(defaults))
	require.InDelta(t, 0.5, ColorRampEvaluate(defaults, 0.5)[0], 1e-6)
	var got []ColorStop
	ramp := ColorRamp([]ColorStop{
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
	green := Color{0, 1, 0, 1}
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
	curve := CurveMapping(peak, CurveMappingOpts{
		Channels: []string{"C", "R", "G"},
		Height:   new(10.0),
		OnChange: func(ch string, points []CurvePoint) {
			gotChannel, gotPoints = ch, points
			calls++
		},
	})
	checkCurveChannels(t, curve, peak)

	// the channel enum switches the graph channel
	enum := curve.Kids[0].Kids[0]
	require.Equal(t, "enum", enum.Type())
	require.Equal(t, []string{"C", "R", "G"}, enum.Items.V)
	root := Column(curve)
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
	graph := curveGraph(curve)
	before := calls
	ctx.Press(graph.X+graph.W/2, graph.Y+graph.H/2, 0)
	require.Greater(t, calls, before)
	require.Equal(t, "G", gotChannel)
	require.Len(t, gotPoints, 3)
	CurveRemoveSelected(curve)
	require.Greater(t, calls, before)
}

func TestNormalBallMappingAndCallback(t *testing.T) {
	var got [3]float64
	ball := NormalBall("Direction", [3]float64{0, -2, 0}, NormalBallOpts{
		Size:     new(5.0),
		OnChange: func(v [3]float64) { got = v },
	})
	require.Equal(t, "normal", ball.Type())
	require.Equal(t, "Direction", ball.Label)
	require.InDelta(t, 5, NormalBallSize(ball), 1e-6)
	require.InDelta(t, 5, ball.HeightUnits, 1e-6)
	v := NormalBallValue(ball)
	require.InDelta(t, 0, v[0], 1e-6)
	require.InDelta(t, -1, v[1], 1e-6)
	require.InDelta(t, 0, v[2], 1e-6)
	require.InDelta(t, -1, ball.Color[1], 1e-6, "the normal class keeps signed components")

	root := Column(ball)
	ctx := coretest.Bind(root)
	SetNormalBallValue(ball, [3]float64{1, 2, 2})
	require.InDelta(t, 1.0/3, got[0], 1e-6)
	require.InDelta(t, 2.0/3, got[1], 1e-6)
	require.InDelta(t, 2.0/3, got[2], 1e-6)

	// aiming the sphere reports through the kit's change event
	ctx.Configure(160, 120)
	ctx.Press(ball.X+ball.W/2, ball.Y+ball.H/2, 0)
	require.InDelta(t, 0, got[0], 1e-6)
	require.InDelta(t, 0, got[1], 1e-6)
	require.InDelta(t, 1, got[2], 1e-6)
}

func TestHistogramMappingAndDraw(t *testing.T) {
	h := Histogram([]float64{0, 1, 0}, HistogramOpts{Height: new(4.0)})
	require.Equal(t, "histogram", h.Type())
	require.InDelta(t, 4, h.HeightUnits, 1e-6)

	root := ColumnWith(StackOpts{Padding: 4}, h)
	ctx := coretest.Bind(root)
	ctx.Configure(200, 120)
	raster := gpu.NewRaster(200, 120)
	ctx.Render(raster, 200, 120, true)
	require.NotZero(t, h.W)
	require.NotZero(t, h.H)
	idx := func(x, y int) uint32 { return raster.Pixels()[y*raster.Width()+x] }
	peak := pixelLum(idx(h.X+h.W/2, h.Y+2))
	back := pixelLum(idx(h.X+2, h.Y+2))
	require.Greater(t, peak, back+30, "the middle bin is the histogram peak")

	// three interleaved channels tint the peaks
	rgb := Histogram([]float64{
		1, 0, 0,
		0, 1, 0,
		0, 0, 1,
	}, HistogramOpts{Height: new(4.0), Channels: 3})
	root2 := ColumnWith(StackOpts{Padding: 4}, rgb)
	ctx2 := coretest.Bind(root2)
	ctx2.Configure(200, 120)
	raster2 := gpu.NewRaster(200, 120)
	ctx2.Render(raster2, 200, 120, true)
	idx2 := func(x, y int) uint32 { return raster2.Pixels()[y*raster2.Width()+x] }
	red := idx2(rgb.X+3, rgb.Y+8)
	blue := idx2(rgb.X+rgb.W-4, rgb.Y+8)
	require.Greater(t, int((red>>16)&0xff), int(red&0xff)+20)
	require.Greater(t, int(blue&0xff), int((blue>>16)&0xff)+20)

	SetHistogramBins(h, []float64{0, 0, 0}, 1)
	SetHistogramBins(h, []float64{0, 1, 0}, 5)
}

func pixelLum(p uint32) int {
	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func TestEditorsHeadlessRender(t *testing.T) {
	ramp := ColorRamp([]ColorStop{
		{Pos: 0, Color: Color{0, 0, 0, 1}},
		{Pos: 1, Color: Color{1, 1, 1, 1}},
	}, ColorRampOpts{})
	curve := CurveMapping([]CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}, CurveMappingOpts{
		Channels: []string{"C", "R", "G"},
	})
	ball := NormalBall("Normal", [3]float64{0, 0, 1}, NormalBallOpts{})
	hist := Histogram([]float64{0, 0.5, 1, 0.5, 0}, HistogramOpts{})
	root := ColumnWith(StackOpts{Padding: 4}, ramp, curve, ball, hist)
	ctx := coretest.Bind(root)
	ctx.Configure(420, 760)
	raster := gpu.NewRaster(420, 760)
	ctx.Render(raster, 420, 760, true)

	for name, n := range map[string]*kit.Node{
		"color ramp":  ramp,
		"curve":       curve,
		"normal ball": ball,
		"histogram":   hist,
	} {
		require.NotZero(t, n.W, name)
		require.NotZero(t, n.H, name)
		require.Greater(t, rectNonZero(raster, n), 0, name)
	}
}

// rectNonZero counts drawn pixels inside a laid-out node.
func rectNonZero(r *gpu.Raster, n *kit.Node) int {
	x0, y0 := n.X, n.Y
	x1, y1 := n.X+n.W, n.Y+n.H
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > r.Width() {
		x1 = r.Width()
	}
	if y1 > r.Height() {
		y1 = r.Height()
	}
	count := 0

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if r.Pixels()[y*r.Width()+x] != 0 {
				count++
			}
		}
	}

	return count
}

func TestColorRampAddStopAt(t *testing.T) {
	n := ColorRamp(nil, ColorRampOpts{})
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
	r := ColorRamp(nil, ColorRampOpts{OnChange: func(s []ColorStop) { got = s }})
	On(r, Handlers{Click: func() {}}) // a later On must not drop rampNotify
	ColorRampAddStop(r)
	require.Len(t, got, 3, "the ramp still reports after On")
}

func TestColorRampUnknownInterpolationNoOp(t *testing.T) {
	r := ColorRamp(nil, ColorRampOpts{Interpolation: "Ease"})
	SetColorRampInterpolation(r, "Ease2")
	require.Equal(t, "Ease", ColorRampInterpolation(r))
}

const maxKitChannels = 4 // the kit curve capacity

func TestCurveMappingChannelCap(t *testing.T) {
	for _, n := range []int{1, 4, 5, 7} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			names := []string{"A", "B", "C", "D", "E", "F", "G"}[:n]
			want := names[:min(n, maxKitChannels)]
			curve := CurveMapping(nil, CurveMappingOpts{Channels: names})
			require.Equal(t, want, CurveChannels(curve))
			if n > 1 {
				require.Equal(t, want, curve.Kids[0].Kids[0].Items.V)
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

func checkRampInterpolation(t *testing.T, ramp *kit.Node) {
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

func checkRampControls(t *testing.T, ramp *kit.Node, red, black, white Color) (*kit.Node, *kit.Node, *kit.Node) {
	t.Helper()
	require.Equal(t, "column", ramp.Type())
	require.Len(t, ramp.Kids, 3)
	band := colorRampBand(ramp)
	require.NotNil(t, band)
	require.Equal(t, "ramp", band.Type())
	require.Equal(t, 3, coloreditors.RampCount(band))
	require.Equal(t, 0, coloreditors.RampActive(band))
	require.Equal(t, "Ease", ColorRampInterpolation(ramp))
	requireStops(t, []ColorStop{{0.8, red}, {0, black}, {0.4, white}}, ColorRampStops(ramp))
	requireStops(t, []ColorStop{{0, black}, {0.4, white}, {0.8, red}}, ColorRampSortedStops(ramp))

	// the active stop is mirrored into the Pos field and the swatch
	pos := colorRampPosField(ramp)
	sw := colorRampSwatch(ramp)
	require.NotNil(t, pos)
	require.NotNil(t, sw)
	require.InDelta(t, 0.8, pos.Value, 1e-6)
	require.InDelta(t, 1, sw.Color[0], 1e-6)
	require.InDelta(t, 0, sw.Color[1], 1e-6)

	return band, pos, sw
}

func TestColorRampControlEvents(t *testing.T) {
	var got []ColorStop
	ramp := ColorRamp(nil, ColorRampOpts{OnChange: func(stops []ColorStop) { got = stops }})
	band, pos, sw := colorRampBand(ramp), colorRampPosField(ramp), colorRampSwatch(ramp)

	// the band's own change reports and re-syncs the controls
	root := Column(ramp)
	coretest.Bind(root)
	coloreditors.RampAddStopAt(band, 0.75)
	require.Equal(t, 3, coloreditors.RampCount(band))
	require.InDelta(t, 0.75, colorRampPosField(ramp).Value, 1e-6)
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

func checkCurveChannels(t *testing.T, curve *kit.Node, peak []CurvePoint) {
	t.Helper()
	require.Equal(t, "column", curve.Type())
	require.Len(t, curve.Kids, 2)
	graph := curveGraph(curve)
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
