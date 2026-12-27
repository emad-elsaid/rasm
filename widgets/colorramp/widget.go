// SPDX-License-Identifier: GPL-3.0-or-later

// Package colorramp edits gradient stops and interpolation.
package colorramp

import (
	"slices"
	"sort"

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
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// ColorStop is one color ramp stop.
type ColorStop struct {
	Pos   float64
	Color colors.Color
}

// ColorRamp edits a gradient through its band and active-stop controls.
type ColorRamp struct {
	Initial              []ColorStop
	InitialInterpolation string
	OnChange             func([]ColorStop)
	rasm.Base
	layout        flex.Layout
	tools         row.Row
	add, remove   button.Button
	gap           separator.Separator
	interpolation dropdown.Dropdown
	band          ramp.Ramp
	details       row.Row
	position      number.Number
	swatch        swatch.Swatch
}

func interpolationNames() []string {
	return []string{"Linear", "Ease", "B-Spline", "Constant"}
}

// Init binds the colorramp at its final address.
func (w *ColorRamp) Init() {
	if w.Widget() != nil {
		return
	}

	w.add.Icon = icons.Add()
	w.add.Tooltip = tooltip.Text("Add a stop after the active one")
	w.add.OnClick = func() { AddStop(w) }
	w.remove.Icon = icons.Remove()
	w.remove.Tooltip = tooltip.Text("Delete the active stop")
	w.remove.OnClick = func() { RemoveStop(w) }
	w.gap.Factor = 1

	w.interpolation.Items = interpolationNames()
	w.interpolation.Initial = w.InitialInterpolation
	w.interpolation.OnChange = func(name string) { SetColorRampInterpolation(w, name) }
	w.tools.InitFixed(4, func(i int) rasm.Widget {
		return [...]rasm.Widget{&w.add, &w.remove, &w.gap, &w.interpolation}[i]
	})

	w.position.Label = "Pos"
	w.position.HasMin = true
	w.position.Vmax = 1
	w.position.Step = 0.01
	w.position.OnChange = func(pos float64) { SetColorRampActivePos(w, pos) }
	w.swatch.OnChange = func(c colors.Color) { SetColorRampActiveColor(w, c) }
	w.details.InitFixed(2, func(i int) rasm.Widget {
		return [...]rasm.Widget{&w.position, &w.swatch}[i]
	})

	w.layout.Direction = flex.Column
	w.layout.Bind(w, nil)
	w.tools.SetItem(&w.add, flex.Item{})
	w.tools.SetItem(&w.remove, flex.Item{})

	// Sync the editor before band callbacks registered through rasm.On.
	rasm.On(&w.band, rasm.Handlers{})

	dispatch := w.band.On

	w.band.On = func(e rasm.Event) {
		if _, ok := e.(rasm.ChangeEvent); ok {
			w.notify()
		}

		dispatch(e)
	}

	if w.Initial != nil {
		setRampStops(&w.band, w.Initial)

		w.Initial = nil
	}

	w.band.SetInterpolation(int(w.interpolation.Value))
	w.InvalidateContent()
}

// ChildCount includes the toolbar, gradient and active-stop controls.
func (*ColorRamp) ChildCount() int {
	return 3
}

// Child returns a control group in display order.
func (w *ColorRamp) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.tools
	case 1:
		return &w.band
	case 2:
		return &w.details
	}

	return nil
}

// Measure returns the preferred size of the controls.
func (w *ColorRamp) Measure(rd *rasm.Renderer) (width, height float32) {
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

// InvalidateContent mirrors the band's active stop into the controls without notifying.
func (w *ColorRamp) InvalidateContent() {
	if w == nil || w.Widget() == nil {
		return
	}

	pos, c, _ := ramp.Get(&w.band, w.band.Active())
	w.position.SetValueInitial(float64(pos))
	w.swatch.SetColor(c)
}

// setRampStops writes stops through Rasm's ramp API.
func setRampStops(band *ramp.Ramp, stops []ColorStop) {
	pos := make([]float32, len(stops))

	cols := make([][4]float32, len(stops))
	for i, s := range stops {
		pos[i] = float32(s.Pos)
		cols[i] = [4]float32(s.Color)
	}

	ramp.Set(band, pos, cols, len(stops))
}

// uiDispatches reports whether the node carries callbacks to run.
func uiDispatches(n *ramp.Ramp) bool {
	ctx := n.Ctx()

	return ctx != nil && ctx.EventsEnabled() && n.On != nil
}

func (w *ColorRamp) notify() {
	w.InvalidateContent()

	if w != nil && w.OnChange != nil {
		w.OnChange(SortedStops(w))
	}
}

// Stops returns stops in storage order.
func Stops(n *ColorRamp) []ColorStop {
	if n == nil || n.Widget() == nil {
		return nil
	}

	out := make([]ColorStop, n.band.Count())
	for i := range out {
		pos, c, _ := ramp.Get(&n.band, i)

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
	if n == nil || n.band.Count() == 0 {
		return ColorStop{}
	}

	pos, c, _ := ramp.Get(&n.band, n.band.Active())

	return ColorStop{Pos: float64(pos), Color: colors.Color(c)}
}

// Interpolation returns the name of the interpolation mode.
func Interpolation(n *ColorRamp) string {
	if n == nil || n.Widget() == nil {
		return ""
	}

	return interpolationNames()[n.band.Interpolation()]
}

// Evaluate samples the gradient at position t.
func Evaluate(n *ColorRamp, t float64) colors.Color {
	if n == nil || n.Widget() == nil {
		return colors.Color{}
	}

	return colors.Color(ramp.Evaluate(&n.band, float32(t)))
}

// SetColorRampStops replaces the stops and reports the sorted stops.
func SetColorRampStops(n *ColorRamp, stops []ColorStop) {
	if n == nil || n.Widget() == nil {
		return
	}

	setRampStops(&n.band, stops)
	n.notify()
}

// SetColorRampInterpolation selects a known interpolation and ignores unknown names.
func SetColorRampInterpolation(n *ColorRamp, name string) {
	if n == nil || n.Widget() == nil {
		return
	}

	names := interpolationNames()
	i := slices.Index(names, name)

	if i < 0 || n.band.Interpolation() == i {
		return
	}

	if !slices.Equal(n.interpolation.Items, names) {
		n.interpolation.SetItems(names)
	}

	n.band.SetInterpolation(i)
	n.interpolation.SetValueInitial(float64(i))
	n.notify()
}

// SetColorRampActive selects the active stop by index.
func SetColorRampActive(n *ColorRamp, i int) {
	if n != nil {
		n.band.SetActive(i)
		n.InvalidateContent()
	}
}

// SetColorRampActivePos moves the active stop, as the Pos field does.
func SetColorRampActivePos(n *ColorRamp, pos float64) {
	if n != nil {
		n.band.SetActivePos(pos)
	}

	n.notify()
}

// SetColorRampActiveColor sets the active stop's color.
func SetColorRampActiveColor(n *ColorRamp, c colors.Color) {
	if n != nil {
		n.band.SetActiveColor([4]float32(c))
	}

	n.notify()
}

// AddStop adds a stop at the given position or halfway to the next stop.
func AddStop(n *ColorRamp, at ...float64) {
	if n == nil || n.Widget() == nil {
		return
	}

	band := &n.band
	active := band.Active()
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

	fallback := !uiDispatches(band)
	band.AddStopAt(pos)

	if fallback {
		n.notify()
	}
}

// RemoveStop removes the active stop and selects the first by position.
func RemoveStop(n *ColorRamp) {
	if n == nil || n.Widget() == nil {
		return
	}

	band := &n.band
	fallback := band.Count() <= 1 || !uiDispatches(band)
	band.RemoveActive()

	if fallback {
		n.notify()
	}
}
