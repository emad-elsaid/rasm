// Data editors: Blender's color ramp, curve mapping, normal ball and
// histogram (the upstream data editors). The node
// classes live in kit/color_editors.go; this file maps the constructor
// arguments, the child controls and the typed callbacks.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package editors

import (
	"math"
	"sort"

	uicore "github.com/emad-elsaid/bui-go/ui/core"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/coloreditors"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
)

// rampInterpolations is the upstream INTERPOLATIONS order.
var rampInterpolations = []string{"Linear", "Ease", "B-Spline", "Constant"}

// ColorStop is one color ramp stop.
type ColorStop struct {
	Pos   float64
	Color uicore.Color
}

// ColorRampOpts is ColorRamp.
type ColorRampOpts struct {
	uicore.StackOpts
	Interpolation string // "Linear" (default), "Ease", "B-Spline", "Constant"
	OnChange      func(stops []ColorStop)
}

// fallbackColorStops is upstream's default black to white ramp.
func fallbackColorStops() []ColorStop {
	return []ColorStop{
		{Pos: 0, Color: uicore.Color{0, 0, 0, 1}},
		{Pos: 1, Color: uicore.Color{1, 1, 1, 1}},
	}
}

// ColorRamp is Blender's color ramp: add and remove stops, interpolation,
// the band (click a stop, drag it, Ctrl+click adds, X/Delete removes) and
// the active stop's position and color. OnChange receives the stops sorted
// by position, as upstream's sorted_stops does.
func ColorRamp(stops []ColorStop, o ColorRampOpts) *kit.Node {
	if stops == nil {
		stops = fallbackColorStops()
	}
	root := kit.NewColumn().BaseWidget()
	o.Apply(root)

	band := coloreditors.NewRamp().BaseWidget()
	setRampStops(band, stops)
	interp := colorRampInterpIndex(o.Interpolation)

	posField := uiwidgets.NumberField("Pos", 0, uiwidgets.NumberOpts{
		Min: new(0.0), Max: new(1.0), Step: new(0.01),
	})
	swatch := uiwidgets.ColorSwatch("", uicore.Color{0, 0, 0, 1}, uiwidgets.SwatchOpts{})
	interpNode := uiwidgets.Dropdown("", rampInterpolations, rampInterpolations[interp], uiwidgets.DropdownOpts{
		ChoiceOpts: uiwidgets.ChoiceOpts{Opts: uicore.Opts{Weight: 3}},
	})
	add := uiwidgets.IconButton("ADD", uiwidgets.IconButtonOpts{
		Opts: uicore.Opts{Fixed: true, Desc: "Add a stop after the active one"}, Emboss: true,
	})
	remove := uiwidgets.IconButton("REMOVE", uiwidgets.IconButtonOpts{
		Opts: uicore.Opts{Fixed: true, Desc: "Delete the active stop"}, Emboss: true,
	})
	tools := uicore.Row(add, remove, uiwidgets.Spacer(uicore.Opts{Weight: 3}), interpNode)

	root.Add(tools)
	root.Add(band)
	root.Add(uicore.Row(posField, swatch))

	notify := func() {
		colorRampSync(root)
		if o.OnChange != nil {
			o.OnChange(ColorRampSortedStops(root))
		}
	}
	setLeaf(root, &leafState{rampNotify: notify})

	uicore.On(band, uicore.Handlers{Change: func(*kit.Node) { notify() }})
	uicore.On(posField, uicore.Handlers{Change: func(n *kit.Node) {
		coloreditors.RampSetActivePos(band, n.Value)
		notify()
	}})
	uicore.On(swatch, uicore.Handlers{Change: func(n *kit.Node) {
		c := n.ColorValue()
		coloreditors.RampSetActiveColor(band, c)
		notify()
	}})
	uicore.On(interpNode, uicore.Handlers{Change: func(n *kit.Node) {
		coloreditors.RampSetInterpolation(band, int(n.Value))
		notify()
	}})
	uicore.On(add, uicore.Handlers{Click: func() { ColorRampAddStop(root) }})
	uicore.On(remove, uicore.Handlers{Click: func() { ColorRampRemoveStop(root) }})

	coloreditors.RampSetInterpolation(band, interp)
	colorRampSync(root)
	return root
}

// colorRampInterpIndex is INTERPOLATIONS.index with a lenient fallback.
func colorRampInterpIndex(name string) int {
	for i, n := range rampInterpolations {
		if n == name {
			return i
		}
	}
	return 0
}

// setRampStops writes stops through the kit's ramp API.
func setRampStops(band *kit.Node, stops []ColorStop) {
	if band == nil {
		return
	}
	if len(stops) > 32 { // RAMP_MAX
		stops = stops[:32]
	}
	pos := make([]float32, len(stops))
	cols := make([][4]float32, len(stops))
	for i, s := range stops {
		pos[i] = float32(s.Pos)
		cols[i] = [4]float32(s.Color)
	}
	coloreditors.RampSet(band, pos, cols, len(stops))
}

// colorRampBand finds the root's band, or returns n when it is a band.
func colorRampBand(n *kit.Node) *kit.Node {
	if n == nil {
		return nil
	}
	if kit.Is[*coloreditors.Ramp](n) {
		return n
	}
	return uicore.FindWidget(n, func(n *kit.Node) bool { return kit.Is[*coloreditors.Ramp](n) })
}

// colorRampPosField finds the position number field.
func colorRampPosField(n *kit.Node) *kit.Node {
	return uicore.FindWidget(n, func(n *kit.Node) bool { return kit.Is[*number.Number](n) })
}

// colorRampSwatch finds the active stop's color swatch.
func colorRampSwatch(n *kit.Node) *kit.Node {
	return uicore.FindWidget(n, func(n *kit.Node) bool { return kit.Is[*colorpicker.Swatch](n) })
}

// colorRampSync writes the active stop into the controls without notifying.
func colorRampSync(n *kit.Node) {
	band := colorRampBand(n)
	if band == nil {
		return
	}
	var pos float32
	var c [4]float32
	count := coloreditors.RampCount(band)
	if count > 0 {
		coloreditors.RampGet(band, coloreditors.RampActive(band), &pos, &c)
	}
	if f := colorRampPosField(n); f != nil {
		f.SetValueInitial(float64(pos))
	}
	if s := colorRampSwatch(n); s != nil {
		s.SetColor(c)
	}
}

// uiDispatches reports whether the node carries callbacks to run.
func uiDispatches(n *kit.Node) bool {
	ctx := n.Ctx()
	return ctx != nil && ctx.Events && n.On != nil
}

// colorRampNotify runs the ColorRamp's OnChange path, if it has one.
func colorRampNotify(n *kit.Node) {
	if s := leafOf(n); s != nil && s.rampNotify != nil {
		s.rampNotify()
	}
}

// ColorRampStops is upstream's ColorRamp.stops: the stops in storage order.
func ColorRampStops(n *kit.Node) []ColorStop {
	band := colorRampBand(n)
	if band == nil {
		return nil
	}
	count := coloreditors.RampCount(band)
	out := make([]ColorStop, count)
	for i := range out {
		var pos float32
		var c [4]float32
		coloreditors.RampGet(band, i, &pos, &c)
		out[i] = ColorStop{Pos: float64(pos), Color: uicore.Color(c)}
	}
	return out
}

// ColorRampSortedStops is upstream's sorted_stops.
func ColorRampSortedStops(n *kit.Node) []ColorStop {
	out := ColorRampStops(n)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Pos < out[j].Pos })
	return out
}

// ColorRampActive is upstream's ColorRamp.active.
func ColorRampActive(n *kit.Node) ColorStop {
	band := colorRampBand(n)
	if band == nil || coloreditors.RampCount(band) == 0 {
		return ColorStop{}
	}
	var pos float32
	var c [4]float32
	coloreditors.RampGet(band, coloreditors.RampActive(band), &pos, &c)
	return ColorStop{Pos: float64(pos), Color: uicore.Color(c)}
}

// ColorRampInterpolation is upstream's ColorRamp.interpolation.
func ColorRampInterpolation(n *kit.Node) string {
	band := colorRampBand(n)
	if band == nil {
		return ""
	}
	i := coloreditors.RampInterpolation(band)
	if i < 0 || i >= len(rampInterpolations) {
		return ""
	}
	return rampInterpolations[i]
}

// ColorRampEvaluate is upstream's ColorRamp.evaluate.
func ColorRampEvaluate(n *kit.Node, t float64) uicore.Color {
	var c [4]float32
	if band := colorRampBand(n); band != nil {
		coloreditors.RampEvaluate(band, float32(t), &c)
	}
	return uicore.Color(c)
}

// SetColorRampStops replaces the stops and reports the sorted stops.
func SetColorRampStops(n *kit.Node, stops []ColorStop) {
	setRampStops(colorRampBand(n), stops)
	colorRampSync(n)
	colorRampNotify(n)
}

// SetColorRampInterpolation selects an interpolation. An unknown name is
// ignored; the constructor falls back to Linear (upstream rejects it).
func SetColorRampInterpolation(n *kit.Node, name string) {
	band := colorRampBand(n)
	if band == nil {
		return
	}
	i := -1
	for k, n := range rampInterpolations {
		if n == name {
			i = k
		}
	}
	if i < 0 {
		return
	}
	if coloreditors.RampInterpolation(band) == i { // upstream's set_value: no change
		return
	}
	coloreditors.RampSetInterpolation(band, i)
	if d := uicore.FindWidget(n, func(n *kit.Node) bool { return kit.Is[*menus.Dropdown](n) }); d != nil {
		d.SetValueInitial(float64(i))
	}
	colorRampNotify(n)
}

// SetColorRampActive selects the active stop by index.
func SetColorRampActive(n *kit.Node, i int) {
	if band := colorRampBand(n); band != nil {
		coloreditors.RampSetActive(band, i)
		colorRampSync(n)
	}
}

// SetColorRampActivePos moves the active stop, as the Pos field does.
func SetColorRampActivePos(n *kit.Node, pos float64) {
	if band := colorRampBand(n); band != nil {
		coloreditors.RampSetActivePos(band, pos)
	}
	colorRampSync(n)
	colorRampNotify(n)
}

// SetColorRampActiveColor sets the active stop's color.
func SetColorRampActiveColor(n *kit.Node, c uicore.Color) {
	if band := colorRampBand(n); band != nil {
		coloreditors.RampSetActiveColor(band, [4]float32(c))
	}
	colorRampSync(n)
	colorRampNotify(n)
}

// ColorRampAddStop adds a stop after the active one, halfway to the next
// stop as upstream's add_stop does. It reports once (upstream's band event and
// explicit call fire twice).
func ColorRampAddStop(n *kit.Node, at ...float64) {
	band := colorRampBand(n)
	if band == nil {
		return
	}
	before := coloreditors.RampCount(band)
	active := coloreditors.RampActive(band)
	pos := 0.0
	if len(at) > 0 {
		pos = at[0] // upstream's add_stop(pos): ramp_add stores it unclamped
	} else if stops := ColorRampStops(band); len(stops) > 0 {
		a := stops[active].Pos
		next, found := 0.0, false
		for _, s := range stops {
			if s.Pos > a && (!found || s.Pos < next) {
				next, found = s.Pos, true
			}
		}
		pos = a
		if found {
			pos = (a + next) / 2
		}
	}
	coloreditors.RampAddStopAt(band, pos)
	if coloreditors.RampCount(band) == before || !uiDispatches(band) {
		colorRampNotify(n) // RAMP_MAX, or no event loop: report once
	}
	colorRampSync(n)
}

// ColorRampRemoveStop deletes the active stop; the first stop in position
// order becomes active, as the kit's remove does.
func ColorRampRemoveStop(n *kit.Node) {
	band := colorRampBand(n)
	if band == nil {
		return
	}
	before := coloreditors.RampCount(band)
	coloreditors.RampRemoveActive(band)
	if coloreditors.RampCount(band) == before || !uiDispatches(band) {
		colorRampNotify(n) // the last stop, or no event loop: report once
	}
	colorRampSync(n)
}

// -- curve mapping ------------------------------------------------------

// CurvePoint is one point of a curve channel.
type CurvePoint struct {
	X, Y float64
}

// CurveMappingOpts is CurveMapping.
type CurveMappingOpts struct {
	uicore.StackOpts
	Channels []string // nil is upstream's ("C",)
	Height   *float64 // widget units; nil keeps upstream's 8
	OnChange func(channel string, points []CurvePoint)
}

// fallbackCurvePoints is upstream's default identity curve.
func fallbackCurvePoints() []CurvePoint {
	return []CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}
}

// MaxCurveChannels is the kit curve's channel capacity; extra names are dropped.
const MaxCurveChannels = 4

// CurveMapping is Blender's curve widget: click the curve to add a point,
// Ctrl+click adds anywhere, drag points, X/Delete removes the selected
// one. Channels adds the channel tabs.
func CurveMapping(points []CurvePoint, o CurveMappingOpts) *kit.Node {
	if points == nil {
		points = fallbackCurvePoints()
	}
	channels := o.Channels
	if len(channels) == 0 {
		channels = []string{"C"}
	}
	if len(channels) > MaxCurveChannels {
		channels = channels[:MaxCurveChannels]
	}
	root := kit.NewColumn().BaseWidget()
	o.Apply(root)

	graph := coloreditors.NewCurve().BaseWidget()
	if o.Height != nil {
		graph.SetHeight(float32(*o.Height))
	}
	coloreditors.CurveSetChannelCount(graph, len(channels))
	for ch := range channels {
		setCurvePoints(graph, ch, points)
	}

	var first *kit.Node
	if len(channels) > 1 {
		first = uiwidgets.EnumRow("", channels, channels[0], uiwidgets.EnumOpts{
			ChoiceOpts: uiwidgets.ChoiceOpts{Opts: uicore.Opts{Weight: 4}},
		})
	} else {
		first = uiwidgets.Spacer(uicore.Opts{Weight: 4})
	}
	reset := uiwidgets.IconButton("LOOP_BACK", uiwidgets.IconButtonOpts{
		Opts: uicore.Opts{Fixed: true, Desc: "Reset the curve"}, Emboss: true,
	})
	tools := uicore.Row(first, reset)
	root.Add(tools)
	root.Add(graph)

	notify := func() {
		if o.OnChange != nil {
			o.OnChange(CurveChannel(root), CurvePoints(root))
		}
	}
	setLeaf(root, &leafState{
		curveNotify:   notify,
		curveChannels: append([]string(nil), channels...),
	})
	if len(channels) > 1 {
		uicore.On(first, uicore.Handlers{Change: func(n *kit.Node) {
			coloreditors.CurveSetChannel(graph, int(n.Value))
		}})
	}
	uicore.On(reset, uicore.Handlers{Click: func() { CurveReset(root) }})
	uicore.On(graph, uicore.Handlers{Change: func(*kit.Node) { notify() }})
	return root
}

// curveGraph finds the root's graph, or returns n when it is a graph.
func curveGraph(n *kit.Node) *kit.Node {
	if n == nil {
		return nil
	}
	if kit.Is[*coloreditors.Curve](n) {
		return n
	}
	return uicore.FindWidget(n, func(n *kit.Node) bool { return kit.Is[*coloreditors.Curve](n) })
}

// CurveChannels is upstream's CurveMapping.channels.
func CurveChannels(n *kit.Node) []string {
	if s := leafOf(n); s != nil && len(s.curveChannels) > 0 {
		return append([]string(nil), s.curveChannels...)
	}
	return []string{"C"}
}

// CurveChannel is upstream's CurveMapping.channel.
func CurveChannel(n *kit.Node) string {
	channels := CurveChannels(n)
	return channels[curveChannelIndex(n, channels)]
}

// curveChannelIndex clamps the kit's channel index to the channel list.
func curveChannelIndex(n *kit.Node, channels []string) int {
	i := 0
	if g := curveGraph(n); g != nil {
		i = coloreditors.CurveChannel(g)
	}
	if i < 0 {
		i = 0
	}
	if i >= len(channels) {
		i = len(channels) - 1
	}
	if i < 0 {
		i = 0
	}
	return i
}

// SetCurveChannel shows a channel by name; an unknown name is a no-op.
func SetCurveChannel(n *kit.Node, name string) {
	for i, ch := range CurveChannels(n) {
		if ch == name {
			if g := curveGraph(n); g != nil {
				coloreditors.CurveSetChannel(g, i)
			}
			if e := uicore.FindWidget(n, func(n *kit.Node) bool { return kit.Is[*menus.Enum](n) }); e != nil {
				e.SetValueInitial(float64(i))
			}
			return
		}
	}
}

// CurvePoints is upstream's CurveMapping.points: the current channel's
// points in storage order.
func CurvePoints(n *kit.Node) []CurvePoint {
	g := curveGraph(n)
	if g == nil {
		return nil
	}
	return curvePointsAt(g, coloreditors.CurveChannel(g))
}

// CurvePointsFor returns channel's points, or nil for an unknown channel.
func CurvePointsFor(n *kit.Node, channel string) []CurvePoint {
	g := curveGraph(n)
	if g == nil {
		return nil
	}
	for i, ch := range CurveChannels(n) {
		if ch == channel {
			return curvePointsAt(g, i)
		}
	}
	return nil
}

// curvePointsAt reads one channel.
func curvePointsAt(g *kit.Node, ch int) []CurvePoint {
	count := coloreditors.CurveCount(g, ch)
	out := make([]CurvePoint, count)
	for i := range out {
		var xy [2]float32
		coloreditors.CurveGet(g, ch, i, &xy)
		out[i] = CurvePoint{X: float64(xy[0]), Y: float64(xy[1])}
	}
	return out
}

// setCurvePoints writes one channel without notifying.
func setCurvePoints(g *kit.Node, ch int, points []CurvePoint) {
	if g == nil {
		return
	}
	xy := make([][2]float32, len(points))
	for i, p := range points {
		xy[i] = [2]float32{float32(p.X), float32(p.Y)}
	}
	coloreditors.CurveSet(g, ch, xy, len(xy))
}

// SetCurvePoints replaces the current channel's points and reports them.
func SetCurvePoints(n *kit.Node, points []CurvePoint) {
	g := curveGraph(n)
	if g == nil {
		return
	}
	setCurvePoints(g, coloreditors.CurveChannel(g), points)
	curveNotify(n)
}

// SetCurvePointsFor replaces a named channel's points.
func SetCurvePointsFor(n *kit.Node, channel string, points []CurvePoint) {
	for i, ch := range CurveChannels(n) {
		if ch == channel {
			setCurvePoints(curveGraph(n), i, points)
			return
		}
	}
}

// CurveEvaluate is upstream's CurveMapping.evaluate for the current channel.
func CurveEvaluate(n *kit.Node, x float64) float64 {
	g := curveGraph(n)
	if g == nil {
		return 0
	}
	return float64(coloreditors.CurveEvaluate(g, coloreditors.CurveChannel(g), float32(x)))
}

// CurveEvaluateChannel is upstream's evaluate(x, channel).
func CurveEvaluateChannel(n *kit.Node, channel string, x float64) float64 {
	g := curveGraph(n)
	if g == nil {
		return 0
	}
	channels := CurveChannels(n)
	for i, ch := range channels {
		if ch == channel {
			return float64(coloreditors.CurveEvaluate(g, i, float32(x)))
		}
	}
	return 0
}

// curveNotify runs the CurveMapping's OnChange path, if it has one.
func curveNotify(n *kit.Node) {
	if s := leafOf(n); s != nil && s.curveNotify != nil {
		s.curveNotify()
	}
}

// CurveReset is upstream's reset: the current channel becomes (0,0)-(1,1).
func CurveReset(n *kit.Node) {
	g := curveGraph(n)
	if g == nil {
		return
	}
	setCurvePoints(g, coloreditors.CurveChannel(g), fallbackCurvePoints())
	curveNotify(n)
}

// CurveRemoveSelected is upstream's remove_selected.
func CurveRemoveSelected(n *kit.Node) {
	if g := curveGraph(n); g != nil {
		coloreditors.CurveRemoveSelected(g)
	}
}

// -- normal ball --------------------------------------------------------

// NormalBallOpts is NormalBall.
type NormalBallOpts struct {
	uicore.Opts
	Size     *float64 // widget units; nil keeps upstream's 4
	OnChange func(value [3]float64)
}

// NormalBall is a direction picker drawn as a lit sphere; drag to aim.
// The label is stored for accessibility; upstream accepts but ignores it.
func NormalBall(label string, value [3]float64, o NormalBallOpts) *kit.Node {
	n := coloreditors.NewNormal().BaseWidget()
	o.Apply(n)
	if label != "" {
		n.SetLabel(label)
	}
	if o.Size != nil {
		n.SetHeight(float32(*o.Size))
	}
	normalBallStore(n, value)
	if o.OnChange != nil {
		cb := o.OnChange
		uicore.On(n, uicore.Handlers{Change: func(n *kit.Node) { cb(NormalBallValue(n)) }})
	}
	return n
}

// normalBallStore normalizes and writes the direction. The kit's "normal"
// class keeps signed components.
func normalBallStore(n *kit.Node, value [3]float64) {
	if n == nil {
		return
	}
	x, y, z := value[0], value[1], value[2]
	l := math.Sqrt(x*x + y*y + z*z)
	if l == 0 {
		l = 1
	}
	n.SetColor([4]float32{
		float32(x / l), float32(y / l), float32(z / l), 1,
	})
}

// NormalBallValue is upstream's NormalBall.value.
func NormalBallValue(n *kit.Node) [3]float64 {
	if n == nil {
		return [3]float64{}
	}
	c, ok := n.ColorValue(), true
	if !ok {
		return [3]float64{}
	}
	return [3]float64{float64(c[0]), float64(c[1]), float64(c[2])}
}

// SetNormalBallValue aims the ball and reports the normalized value.
func SetNormalBallValue(n *kit.Node, value [3]float64) {
	normalBallStore(n, value)
	if h := uicore.Callbacks(n); h.Change != nil {
		h.Change(n)
	}
}

// NormalBallSize is upstream's size, in widget units.
func NormalBallSize(n *kit.Node) float64 {
	if n == nil {
		return 0
	}
	return n.HeightValue()
}

// -- histogram ----------------------------------------------------------

// HistogramOpts is Histogram.
type HistogramOpts struct {
	uicore.Opts
	Height   *float64 // widget units; nil keeps upstream's 5
	Channels int      // 1 (default) luma, 3 interleaved RGB
}

// Histogram is an image histogram (display only). Bins are 0..1 values;
// with Channels 3 they are interleaved r, g, b triples (upstream's tuple
// bins auto-detection has no Go equivalent; flatten them).
func Histogram(bins []float64, o HistogramOpts) *kit.Node {
	n := coloreditors.NewHistogram().BaseWidget()
	o.Apply(n)
	if o.Height != nil {
		n.SetHeight(float32(*o.Height))
	}
	SetHistogramBins(n, bins, o.Channels)
	return n
}

// SetHistogramBins replaces the bins through coloreditors.HistogramSet.
func SetHistogramBins(n *kit.Node, bins []float64, channels int) {
	if n == nil {
		return
	}
	if channels < 1 {
		channels = 1
	}
	if channels > 3 {
		channels = 3
	}
	f := make([]float32, len(bins))
	for i, b := range bins {
		f[i] = float32(b)
	}
	coloreditors.HistogramSet(n, f, len(f)/channels, channels)
}
