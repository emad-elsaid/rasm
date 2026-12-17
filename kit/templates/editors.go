// SPDX-License-Identifier: GPL-3.0-or-later

package templates

import (
	"slices"
	"sort"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/coloreditors"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
)

// rampInterpolations is the upstream INTERPOLATIONS order.
var rampInterpolations = []string{"Linear", "Ease", "B-Spline", "Constant"}

// ColorStop is one color ramp stop.
type ColorStop struct {
	Pos   float64
	Color kit.Color
}

// ColorRamp edits a gradient through its band and active-stop controls.
type ColorRamp struct {
	kit.Column
	band          *coloreditors.Ramp
	position      *number.Number
	swatch        *colorpicker.Swatch
	interpolation *menus.Dropdown
	onChange      func([]ColorStop)
}

// ColorRampOpts configures NewColorRamp.
type ColorRampOpts struct {
	kit.StackOpts
	Interpolation string // "Linear" (default), "Ease", "B-Spline", "Constant"
	OnChange      func(stops []ColorStop)
}

// fallbackColorStops is upstream's default black to white ramp.
func fallbackColorStops() []ColorStop {
	return []ColorStop{
		{Pos: 0, Color: kit.Color{0, 0, 0, 1}},
		{Pos: 1, Color: kit.Color{1, 1, 1, 1}},
	}
}

// NewColorRamp edits ramp stops and reports them sorted by position.
func NewColorRamp(stops []ColorStop, o ColorRampOpts) *ColorRamp {
	if stops == nil {
		stops = fallbackColorStops()
	}

	band := coloreditors.NewRamp()
	setRampStops(band, stops)
	interp := max(0, slices.Index(rampInterpolations, o.Interpolation))

	posField := number.NewNumberField("Pos", 0, number.NumberOpts{
		Min: new(0.0), Max: new(1.0), Step: new(0.01),
	})
	swatch := colorpicker.NewColorSwatch("", kit.Color{0, 0, 0, 1}, colorpicker.SwatchOpts{})
	interpNode := menus.NewDropdown("", rampInterpolations, rampInterpolations[interp], menus.DropdownOpts{
		Weight: 3,
	})
	add := controls.NewIconButton("ADD", controls.IconButtonOpts{
		Fixed: true, Desc: "Add a stop after the active one", Emboss: true,
	})
	remove := controls.NewIconButton("REMOVE", controls.IconButtonOpts{
		Fixed: true, Desc: "Delete the active stop", Emboss: true,
	})
	tools := kit.NewRow(add, remove, kit.NewSpacer(kit.Opts{Weight: 3}), interpNode)

	root := &ColorRamp{
		band: band, position: posField, swatch: swatch,
		interpolation: interpNode, onChange: o.OnChange,
	}
	initStack(root, o.StackOpts, tools, band, kit.NewRow(posField, swatch))

	kit.On(band, kit.Handlers{Change: func(kit.Widget) { root.notify() }})
	kit.On(posField, kit.Handlers{Change: func(kit.Widget) {
		coloreditors.RampSetActivePos(band, posField.Value)
		root.notify()
	}})
	kit.On(swatch, kit.Handlers{Change: func(kit.Widget) {
		c := swatch.ColorValue()
		coloreditors.RampSetActiveColor(band, c)
		root.notify()
	}})
	kit.On(interpNode, kit.Handlers{Change: func(kit.Widget) {
		coloreditors.RampSetInterpolation(band, int(interpNode.Value))
		root.notify()
	}})
	kit.On(add, kit.Handlers{Click: func() { ColorRampAddStop(root) }})
	kit.On(remove, kit.Handlers{Click: func() { ColorRampRemoveStop(root) }})

	coloreditors.RampSetInterpolation(band, interp)
	colorRampSync(root)

	return root
}

// setRampStops writes stops through the kit's ramp API.
func setRampStops(band *coloreditors.Ramp, stops []ColorStop) {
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

// colorRampSync writes the active stop into the controls without notifying.
func colorRampSync(n *ColorRamp) {
	if n == nil || n.band == nil {
		return
	}
	band := n.band
	pos, c, _ := coloreditors.RampGet(band, coloreditors.RampActive(band))
	if f := n.position; f != nil {
		f.SetValueInitial(float64(pos))
	}
	if s := n.swatch; s != nil {
		s.SetColor(c)
	}
}

// uiDispatches reports whether the node carries callbacks to run.
func uiDispatches(n *coloreditors.Ramp) bool {
	ctx := n.Ctx()

	return ctx != nil && ctx.Events && n.On != nil
}

func (n *ColorRamp) notify() {
	colorRampSync(n)
	if n != nil && n.onChange != nil {
		n.onChange(ColorRampSortedStops(n))
	}
}

// ColorRampStops is upstream's ColorRamp.stops: the stops in storage order.
func ColorRampStops(n *ColorRamp) []ColorStop {
	if n == nil || n.band == nil {
		return nil
	}
	band := n.band
	count := coloreditors.RampCount(band)

	out := make([]ColorStop, count)
	for i := range out {
		pos, c, _ := coloreditors.RampGet(band, i)
		out[i] = ColorStop{Pos: float64(pos), Color: kit.Color(c)}
	}

	return out
}

// ColorRampSortedStops is upstream's sorted_stops.
func ColorRampSortedStops(n *ColorRamp) []ColorStop {
	out := ColorRampStops(n)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Pos < out[j].Pos })

	return out
}

// ColorRampActive is upstream's ColorRamp.active.
func ColorRampActive(n *ColorRamp) ColorStop {
	if n == nil || n.band == nil || coloreditors.RampCount(n.band) == 0 {
		return ColorStop{}
	}
	band := n.band
	pos, c, _ := coloreditors.RampGet(band, coloreditors.RampActive(band))

	return ColorStop{Pos: float64(pos), Color: kit.Color(c)}
}

// ColorRampInterpolation is upstream's ColorRamp.interpolation.
func ColorRampInterpolation(n *ColorRamp) string {
	if n == nil || n.band == nil {
		return ""
	}
	band := n.band
	i := coloreditors.RampInterpolation(band)
	if i < 0 || i >= len(rampInterpolations) {
		return ""
	}

	return rampInterpolations[i]
}

// ColorRampEvaluate is upstream's ColorRamp.evaluate.
func ColorRampEvaluate(n *ColorRamp, t float64) kit.Color {
	var c [4]float32
	if n != nil && n.band != nil {
		c = coloreditors.RampEvaluate(n.band, float32(t))
	}

	return kit.Color(c)
}

// SetColorRampStops replaces the stops and reports the sorted stops.
func SetColorRampStops(n *ColorRamp, stops []ColorStop) {
	if n == nil {
		return
	}
	setRampStops(n.band, stops)
	n.notify()
}

// SetColorRampInterpolation selects a known interpolation and ignores unknown names.
func SetColorRampInterpolation(n *ColorRamp, name string) {
	if n == nil || n.band == nil {
		return
	}
	band := n.band
	i := slices.Index(rampInterpolations, name)
	if i < 0 {
		return
	}
	if coloreditors.RampInterpolation(band) == i { // upstream's set_value: no change
		return
	}
	coloreditors.RampSetInterpolation(band, i)
	if d := n.interpolation; d != nil {
		d.SetValueInitial(float64(i))
	}
	n.notify()
}

// SetColorRampActive selects the active stop by index.
func SetColorRampActive(n *ColorRamp, i int) {
	if n != nil && n.band != nil {
		coloreditors.RampSetActive(n.band, i)
		colorRampSync(n)
	}
}

// SetColorRampActivePos moves the active stop, as the Pos field does.
func SetColorRampActivePos(n *ColorRamp, pos float64) {
	if n != nil && n.band != nil {
		coloreditors.RampSetActivePos(n.band, pos)
	}
	n.notify()
}

// SetColorRampActiveColor sets the active stop's color.
func SetColorRampActiveColor(n *ColorRamp, c kit.Color) {
	if n != nil && n.band != nil {
		coloreditors.RampSetActiveColor(n.band, [4]float32(c))
	}
	n.notify()
}

// ColorRampAddStop adds a stop at the given position or halfway to the next stop.
func ColorRampAddStop(n *ColorRamp, at ...float64) {
	if n == nil || n.band == nil {
		return
	}
	band := n.band
	before := coloreditors.RampCount(band)
	active := coloreditors.RampActive(band)
	pos := 0.0
	if len(at) > 0 {
		pos = at[0] // upstream's add_stop(pos): ramp_add stores it unclamped
	} else if stops := ColorRampStops(n); len(stops) > 0 {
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
		n.notify() // RAMP_MAX, or no event loop: report once
	}
	colorRampSync(n)
}

// ColorRampRemoveStop removes the active stop and selects the first by position.
func ColorRampRemoveStop(n *ColorRamp) {
	if n == nil || n.band == nil {
		return
	}
	band := n.band
	before := coloreditors.RampCount(band)
	coloreditors.RampRemoveActive(band)
	if coloreditors.RampCount(band) == before || !uiDispatches(band) {
		n.notify() // the last stop, or no event loop: report once
	}
	colorRampSync(n)
}

// -- curve mapping ------------------------------------------------------

// CurvePoint is one point of a curve channel.
type CurvePoint struct {
	X, Y float64
}

// CurveMapping edits one channel at a time in a shared curve graph.
type CurveMapping struct {
	kit.Column
	graph    *coloreditors.Curve
	selector *menus.Enum
	channels []string
	onChange func(string, []CurvePoint)
}

// CurveMappingOpts configures NewCurveMapping.
type CurveMappingOpts struct {
	kit.StackOpts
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

// NewCurveMapping creates a point editor with tabs for multiple channels.
func NewCurveMapping(points []CurvePoint, o CurveMappingOpts) *CurveMapping {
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

	graph := coloreditors.NewCurve()
	if o.Height != nil {
		graph.SetHeight(float32(*o.Height))
	}
	coloreditors.CurveSetChannelCount(graph, len(channels))

	for ch := range channels {
		writeCurveChannel(graph, ch, points)
	}

	root := &CurveMapping{graph: graph, channels: append([]string(nil), channels...), onChange: o.OnChange}
	var first kit.Widget
	if len(channels) > 1 {
		root.selector = menus.NewEnumRow("", channels, channels[0], menus.EnumOpts{
			Weight: 4,
		})
		first = root.selector
	} else {
		first = kit.NewSpacer(kit.Opts{Weight: 4})
	}
	reset := controls.NewIconButton("LOOP_BACK", controls.IconButtonOpts{
		Fixed: true, Desc: "Reset the curve", Emboss: true,
	})
	tools := kit.NewRow(first, reset)
	initStack(root, o.StackOpts, tools, graph)

	if enum := root.selector; enum != nil {
		kit.On(enum, kit.Handlers{Change: func(kit.Widget) {
			coloreditors.CurveSetChannel(graph, int(enum.Value))
		}})
	}
	kit.On(reset, kit.Handlers{Click: func() { CurveReset(root) }})
	kit.On(graph, kit.Handlers{Change: func(kit.Widget) { root.notify() }})

	return root
}

// CurveChannels is upstream's CurveMapping.channels.
func CurveChannels(n *CurveMapping) []string {
	if n != nil && len(n.channels) > 0 {
		return append([]string(nil), n.channels...)
	}

	return []string{"C"}
}

// CurveChannel is upstream's CurveMapping.channel.
func CurveChannel(n *CurveMapping) string {
	if n == nil || len(n.channels) == 0 {
		return "C"
	}
	i := coloreditors.CurveChannel(n.graph)

	return n.channels[max(0, min(i, len(n.channels)-1))]
}

// SetCurveChannel shows a channel by name; an unknown name is a no-op.
func SetCurveChannel(n *CurveMapping, name string) {
	if n == nil {
		return
	}
	i := slices.Index(n.channels, name)
	if i < 0 {
		return
	}
	coloreditors.CurveSetChannel(n.graph, i)
	if n.selector != nil {
		n.selector.SetValueInitial(float64(i))
	}
}

// CurvePoints returns the current channel’s points in storage order.
func CurvePoints(n *CurveMapping) []CurvePoint {
	if n == nil || n.graph == nil {
		return nil
	}
	g := n.graph

	return curvePointsAt(g, coloreditors.CurveChannel(g))
}

// CurvePointsFor returns channel's points, or nil for an unknown channel.
func CurvePointsFor(n *CurveMapping, channel string) []CurvePoint {
	if n == nil || n.graph == nil {
		return nil
	}
	if i := slices.Index(n.channels, channel); i >= 0 {
		return curvePointsAt(n.graph, i)
	}

	return nil
}

// curvePointsAt reads one channel.
func curvePointsAt(g *coloreditors.Curve, ch int) []CurvePoint {
	count := coloreditors.CurveCount(g, ch)

	out := make([]CurvePoint, count)
	for i := range out {
		xy, _ := coloreditors.CurveGet(g, ch, i)
		out[i] = CurvePoint{X: float64(xy[0]), Y: float64(xy[1])}
	}

	return out
}

// writeCurveChannel writes one channel without notifying.
func writeCurveChannel(g *coloreditors.Curve, ch int, points []CurvePoint) {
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
func SetCurvePoints(n *CurveMapping, points []CurvePoint) {
	if n == nil || n.graph == nil {
		return
	}
	g := n.graph
	writeCurveChannel(g, coloreditors.CurveChannel(g), points)
	n.notify()
}

// SetCurvePointsFor replaces a named channel's points.
func SetCurvePointsFor(n *CurveMapping, channel string, points []CurvePoint) {
	if n == nil {
		return
	}
	if i := slices.Index(n.channels, channel); i >= 0 {
		writeCurveChannel(n.graph, i, points)
	}
}

// CurveEvaluate is upstream's CurveMapping.evaluate for the current channel.
func CurveEvaluate(n *CurveMapping, x float64) float64 {
	if n == nil || n.graph == nil {
		return 0
	}
	g := n.graph

	return float64(coloreditors.CurveEvaluate(g, coloreditors.CurveChannel(g), float32(x)))
}

// CurveEvaluateChannel is upstream's evaluate(x, channel).
func CurveEvaluateChannel(n *CurveMapping, channel string, x float64) float64 {
	if n == nil || n.graph == nil {
		return 0
	}
	if i := slices.Index(n.channels, channel); i >= 0 {
		return float64(coloreditors.CurveEvaluate(n.graph, i, float32(x)))
	}

	return 0
}

func (n *CurveMapping) notify() {
	if n != nil && n.onChange != nil {
		n.onChange(CurveChannel(n), CurvePoints(n))
	}
}

// CurveReset is upstream's reset: the current channel becomes (0,0)-(1,1).
func CurveReset(n *CurveMapping) {
	if n == nil || n.graph == nil {
		return
	}
	g := n.graph
	writeCurveChannel(g, coloreditors.CurveChannel(g), fallbackCurvePoints())
	n.notify()
}

// CurveRemoveSelected is upstream's remove_selected.
func CurveRemoveSelected(n *CurveMapping) {
	if n != nil && n.graph != nil {
		coloreditors.CurveRemoveSelected(n.graph)
	}
}
