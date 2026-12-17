// SPDX-License-Identifier: GPL-3.0-or-later

// Package colorramp edits gradient stops and interpolation.
package colorramp

import (
	"slices"
	"sort"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/ramp"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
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
	column.Column
	band          *ramp.Ramp
	position      *number.Number
	swatch        *swatch.Swatch
	interpolation *dropdown.Dropdown
	onChange      func([]ColorStop)
}

// fallbackColorStops is upstream's default black to white ramp.
func fallbackColorStops() []ColorStop {
	return []ColorStop{
		{Pos: 0, Color: kit.Color{0, 0, 0, 1}},
		{Pos: 1, Color: kit.Color{1, 1, 1, 1}},
	}
}

// New edits ramp stops and reports them sorted by position.
func New(stops []ColorStop, o Opt) *ColorRamp {
	if stops == nil {
		stops = fallbackColorStops()
	}

	band := ramp.New()
	setRampStops(band, stops)
	interp := max(0, slices.Index(rampInterpolations, o.Interpolation))

	posField := number.New("Pos", 0, number.Opt{
		Min: new(0.0), Max: new(1.0), Step: new(0.01),
	})
	swatch := swatch.New("", kit.Color{0, 0, 0, 1}, swatch.Opt{})
	interpNode := dropdown.New("", rampInterpolations, rampInterpolations[interp], dropdown.Opt{
		Weight: 3,
	})
	add := button.New("", button.Opt{
		Icon: "ADD", Fixed: true, Desc: "Add a stop after the active one",
	})
	remove := button.New("", button.Opt{
		Icon: "REMOVE", Fixed: true, Desc: "Delete the active stop",
	})
	gap := separator.New(separator.Opt{Factor: new(1.0), Weight: 3})
	tools := row.New(row.Opt{}, add, remove, gap, interpNode)

	root := &ColorRamp{
		band: band, position: posField, swatch: swatch,
		interpolation: interpNode, onChange: o.OnChange,
	}
	kit.InitStack(root, o.StackOpt, []kit.Widget{tools, band, row.New(row.Opt{}, posField, swatch)})

	kit.On(band, kit.Handlers{Change: func(kit.Widget) { root.notify() }})
	kit.On(posField, kit.Handlers{Change: func(kit.Widget) {
		ramp.RampSetActivePos(band, posField.Value)
		root.notify()
	}})
	kit.On(swatch, kit.Handlers{Change: func(kit.Widget) {
		c := swatch.ColorValue()
		ramp.RampSetActiveColor(band, c)
		root.notify()
	}})
	kit.On(interpNode, kit.Handlers{Change: func(kit.Widget) {
		ramp.RampSetInterpolation(band, int(interpNode.Value))
		root.notify()
	}})
	kit.On(add, kit.Handlers{Click: func() { ColorRampAddStop(root) }})
	kit.On(remove, kit.Handlers{Click: func() { ColorRampRemoveStop(root) }})

	ramp.RampSetInterpolation(band, interp)
	colorRampSync(root)

	return root
}

// setRampStops writes stops through the kit's ramp API.
func setRampStops(band *ramp.Ramp, stops []ColorStop) {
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
	ramp.RampSet(band, pos, cols, len(stops))
}

// colorRampSync writes the active stop into the controls without notifying.
func colorRampSync(n *ColorRamp) {
	if n == nil || n.band == nil {
		return
	}
	band := n.band
	pos, c, _ := ramp.RampGet(band, ramp.RampActive(band))
	if f := n.position; f != nil {
		f.SetValueInitial(float64(pos))
	}
	if s := n.swatch; s != nil {
		s.SetColor(c)
	}
}

// uiDispatches reports whether the node carries callbacks to run.
func uiDispatches(n *ramp.Ramp) bool {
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
	count := ramp.RampCount(band)

	out := make([]ColorStop, count)
	for i := range out {
		pos, c, _ := ramp.RampGet(band, i)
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
	if n == nil || n.band == nil || ramp.RampCount(n.band) == 0 {
		return ColorStop{}
	}
	band := n.band
	pos, c, _ := ramp.RampGet(band, ramp.RampActive(band))

	return ColorStop{Pos: float64(pos), Color: kit.Color(c)}
}

// ColorRampInterpolation is upstream's ColorRamp.interpolation.
func ColorRampInterpolation(n *ColorRamp) string {
	if n == nil || n.band == nil {
		return ""
	}
	band := n.band
	i := ramp.RampInterpolation(band)
	if i < 0 || i >= len(rampInterpolations) {
		return ""
	}

	return rampInterpolations[i]
}

// ColorRampEvaluate is upstream's ColorRamp.evaluate.
func ColorRampEvaluate(n *ColorRamp, t float64) kit.Color {
	var c [4]float32
	if n != nil && n.band != nil {
		c = ramp.RampEvaluate(n.band, float32(t))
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
	if ramp.RampInterpolation(band) == i { // upstream's set_value: no change
		return
	}
	ramp.RampSetInterpolation(band, i)
	if d := n.interpolation; d != nil {
		d.SetValueInitial(float64(i))
	}
	n.notify()
}

// SetColorRampActive selects the active stop by index.
func SetColorRampActive(n *ColorRamp, i int) {
	if n != nil && n.band != nil {
		ramp.RampSetActive(n.band, i)
		colorRampSync(n)
	}
}

// SetColorRampActivePos moves the active stop, as the Pos field does.
func SetColorRampActivePos(n *ColorRamp, pos float64) {
	if n != nil && n.band != nil {
		ramp.RampSetActivePos(n.band, pos)
	}
	n.notify()
}

// SetColorRampActiveColor sets the active stop's color.
func SetColorRampActiveColor(n *ColorRamp, c kit.Color) {
	if n != nil && n.band != nil {
		ramp.RampSetActiveColor(n.band, [4]float32(c))
	}
	n.notify()
}

// ColorRampAddStop adds a stop at the given position or halfway to the next stop.
func ColorRampAddStop(n *ColorRamp, at ...float64) {
	if n == nil || n.band == nil {
		return
	}
	band := n.band
	before := ramp.RampCount(band)
	active := ramp.RampActive(band)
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
	ramp.RampAddStopAt(band, pos)
	if ramp.RampCount(band) == before || !uiDispatches(band) {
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
	before := ramp.RampCount(band)
	ramp.RampRemoveActive(band)
	if ramp.RampCount(band) == before || !uiDispatches(band) {
		n.notify() // the last stop, or no event loop: report once
	}
	colorRampSync(n)
}
