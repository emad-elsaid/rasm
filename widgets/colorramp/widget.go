// SPDX-License-Identifier: GPL-3.0-or-later

// Package colorramp edits gradient stops and interpolation.
package colorramp

import (
	"slices"
	"sort"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/ramp"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/swatch"
)

func interpolationNames() [4]string {
	return [4]string{"Linear", "Ease", "B-Spline", "Constant"}
}

// ColorStop is one color ramp stop.
type ColorStop struct {
	Pos   float64
	Color colors.Color
}

// ColorRamp edits a gradient through its band and active-stop controls.
type ColorRamp struct {
	rasm.Base
	layout        flex.Layout
	band          *ramp.Ramp
	position      *number.Number
	swatch        *swatch.Swatch
	interpolation *dropdown.Dropdown
	onChange      func([]ColorStop)
}

func fallbackColorStops() []ColorStop {
	return []ColorStop{
		{Pos: 0, Color: colors.Color{0, 0, 0, 1}},
		{Pos: 1, Color: colors.Color{1, 1, 1, 1}},
	}
}

// New edits ramp stops and reports them sorted by position.
func New(stops []ColorStop, o Opt) *ColorRamp {
	if stops == nil {
		stops = fallbackColorStops()
	}

	band := ramp.New()
	setRampStops(band, stops)

	names := interpolationNames()
	interp := max(0, slices.Index(names[:], o.Interpolation))

	posField := number.New("Pos", 0, number.Opt{
		Min: new(0.0), Max: new(1.0), Step: new(0.01),
	})
	swatch := swatch.New("", colors.Color{0, 0, 0, 1}, swatch.Opt{})
	interpNode := dropdown.New("", names[:], names[interp], dropdown.Opt{})
	add := button.New("", button.Opt{
		Icon: icons.Add(), Tooltip: tooltip.Text("Add a stop after the active one"),
	})
	remove := button.New("", button.Opt{
		Icon: icons.Remove(), Tooltip: tooltip.Text("Delete the active stop"),
	})
	gap := separator.New(separator.Opt{Factor: new(1.0)})
	tools := row.New(
		row.Opt{Items: []flex.Item{{}, {}}},
		add,
		remove,
		gap,
		interpNode,
	)

	root := &ColorRamp{
		band: band, position: posField, swatch: swatch,
		interpolation: interpNode, onChange: o.OnChange,
	}
	options := flex.Opt{Opt: o.Opt, Direction: flex.Column}
	root.layout.Init(root, options, []rasm.Widget{tools, band, row.New(row.Opt{}, posField, swatch)})

	rasm.On(band, rasm.Handlers{Change: func(rasm.Widget) { root.notify() }})
	rasm.On(posField, rasm.Handlers{Change: func(rasm.Widget) {
		ramp.SetActivePos(band, posField.Value)
		root.notify()
	}})
	rasm.On(swatch, rasm.Handlers{Change: func(rasm.Widget) {
		c := swatch.ColorValue()
		ramp.SetActiveColor(band, c)
		root.notify()
	}})
	rasm.On(interpNode, rasm.Handlers{Change: func(rasm.Widget) {
		ramp.SetInterpolation(band, int(interpNode.Value))
		root.notify()
	}})
	rasm.On(add, rasm.Handlers{Click: func() { AddStop(root) }})
	rasm.On(remove, rasm.Handlers{Click: func() { RemoveStop(root) }})

	ramp.SetInterpolation(band, interp)
	colorRampSync(root)

	return root
}

// Measure returns the preferred size of the controls.
func (w *ColorRamp) Measure(rd *rasm.Renderer) (float32, float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *ColorRamp) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
}

// Detached clears the removed control's layout rules and cached size.
func (w *ColorRamp) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// WidgetInfo identifies the colorramp composite.
func (*ColorRamp) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "colorramp"}
}

// setRampStops writes stops through Rasm's ramp API.
func setRampStops(band *ramp.Ramp, stops []ColorStop) {
	if band == nil {
		return
	}

	pos := make([]float32, len(stops))

	cols := make([][4]float32, len(stops))
	for i, s := range stops {
		pos[i] = float32(s.Pos)
		cols[i] = [4]float32(s.Color)
	}

	ramp.Set(band, pos, cols, len(stops))
}

// colorRampSync writes the active stop into the controls without notifying.
func colorRampSync(n *ColorRamp) {
	if n == nil || n.band == nil {
		return
	}

	band := n.band
	pos, c, _ := ramp.Get(band, ramp.Active(band))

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

	return ctx != nil && ctx.EventsEnabled() && n.On != nil
}

func (n *ColorRamp) notify() {
	colorRampSync(n)

	if n != nil && n.onChange != nil {
		n.onChange(SortedStops(n))
	}
}

// Stops returns stops in storage order.
func Stops(n *ColorRamp) []ColorStop {
	if n == nil || n.band == nil {
		return nil
	}

	band := n.band
	count := ramp.Count(band)

	out := make([]ColorStop, count)
	for i := range out {
		pos, c, _ := ramp.Get(band, i)

		out[i] = ColorStop{Pos: float64(pos), Color: colors.Color(c)}
	}

	return out
}

// SortedStops returns stops ordered by position.
func SortedStops(n *ColorRamp) []ColorStop {
	out := Stops(n)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Pos < out[j].Pos })

	return out
}

// Active returns the active stop or a zero ColorStop if the ramp is empty.
func Active(n *ColorRamp) ColorStop {
	if n == nil || n.band == nil || ramp.Count(n.band) == 0 {
		return ColorStop{}
	}

	band := n.band
	pos, c, _ := ramp.Get(band, ramp.Active(band))

	return ColorStop{Pos: float64(pos), Color: colors.Color(c)}
}

// Interpolation returns the name of the interpolation mode.
func Interpolation(n *ColorRamp) string {
	if n == nil || n.band == nil {
		return ""
	}

	band := n.band
	i := ramp.Interpolation(band)

	names := interpolationNames()
	if i < 0 || i >= len(names) {
		return ""
	}

	return names[i]
}

// Evaluate samples the gradient at position t.
func Evaluate(n *ColorRamp, t float64) colors.Color {
	var c [4]float32

	if n != nil && n.band != nil {
		c = ramp.Evaluate(n.band, float32(t))
	}

	return colors.Color(c)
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
	names := interpolationNames()
	i := slices.Index(names[:], name)

	if i < 0 {
		return
	}

	if ramp.Interpolation(band) == i {
		return
	}

	ramp.SetInterpolation(band, i)

	if d := n.interpolation; d != nil {
		d.SetValueInitial(float64(i))
	}

	n.notify()
}

// SetColorRampActive selects the active stop by index.
func SetColorRampActive(n *ColorRamp, i int) {
	if n != nil && n.band != nil {
		ramp.SetActive(n.band, i)
		colorRampSync(n)
	}
}

// SetColorRampActivePos moves the active stop, as the Pos field does.
func SetColorRampActivePos(n *ColorRamp, pos float64) {
	if n != nil && n.band != nil {
		ramp.SetActivePos(n.band, pos)
	}

	n.notify()
}

// SetColorRampActiveColor sets the active stop's color.
func SetColorRampActiveColor(n *ColorRamp, c colors.Color) {
	if n != nil && n.band != nil {
		ramp.SetActiveColor(n.band, [4]float32(c))
	}

	n.notify()
}

// AddStop adds a stop at the given position or halfway to the next stop.
func AddStop(n *ColorRamp, at ...float64) {
	if n == nil || n.band == nil {
		return
	}

	band := n.band
	active := ramp.Active(band)
	pos := 0.0

	if len(at) > 0 {
		pos = at[0] // Adding a stop preserves its unclamped position.
	} else if stops := Stops(n); len(stops) > 0 {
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

	ramp.AddStopAt(band, pos)

	if !uiDispatches(band) {
		n.notify()
	}

	colorRampSync(n)
}

// RemoveStop removes the active stop and selects the first by position.
func RemoveStop(n *ColorRamp) {
	if n == nil || n.band == nil {
		return
	}

	band := n.band
	before := ramp.Count(band)
	ramp.RemoveActive(band)

	if ramp.Count(band) == before || !uiDispatches(band) {
		n.notify() // the last stop, or no event loop: report once
	}

	colorRampSync(n)
}
