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
	rasm.Base

	Initial              []ColorStop
	InitialInterpolation string
	OnChange             func([]ColorStop)
	layout               flex.Layouter
	tools                row.Row
	add, remove          button.Button
	gap                  separator.Separator
	interpolation        dropdown.Dropdown
	band                 ramp.Ramp
	details              row.Row
	position             number.Number
	swatch               swatch.Swatch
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
	w.add.OnClick = func() { w.AddStop() }
	w.remove.Icon = icons.Remove()
	w.remove.Tooltip = tooltip.Text("Delete the active stop")
	w.remove.OnClick = w.RemoveStop
	w.gap.Factor = 1

	w.interpolation.Items = interpolationNames()
	w.interpolation.Initial = w.InitialInterpolation
	w.interpolation.OnChange = func(name string) { w.SetInterpolation(name) }
	w.tools.InitFixed(4, func(i int) rasm.Widget {
		return [...]rasm.Widget{&w.add, &w.remove, &w.gap, &w.interpolation}[i]
	})

	w.position.Label.String = "Pos"
	w.position.HasMin, w.position.Vmax = true, 1
	w.position.Step = 0.01
	w.position.OnChange = func(pos float64) { w.SetActivePos(pos) }
	w.swatch.OnChange = func(c colors.Color) { w.SetActiveColor(c) }
	w.details.InitFixed(2, func(i int) rasm.Widget {
		return [...]rasm.Widget{&w.position, &w.swatch}[i]
	})

	w.layout.Direction = flex.Column
	w.layout.Bind(w, nil)
	w.tools.SetItem(&w.add, flex.Item{})
	w.tools.SetItem(&w.remove, flex.Item{})
	w.tools.SetItem(&w.interpolation, flex.Item{Shrink: 1})
	w.details.SetItem(&w.position, flex.Item{Grow: 1, Shrink: 1})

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

// Layout returns the preferred size of the controls.
func (w *ColorRamp) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	return w.layout.Layout(rd, limits)
}

// Detached clears the removed control's layout rules and cached size.
func (w *ColorRamp) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// Metadata identifies the colorramp composite.
func (*ColorRamp) Metadata() rasm.Metadata {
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

	cols := make([]colors.Color, len(stops))
	for i, s := range stops {
		pos[i] = float32(s.Pos)
		cols[i] = s.Color
	}

	ramp.Set(band, pos, cols, len(stops))
}

// uiDispatches reports whether the node carries callbacks to run.
func uiDispatches(n *ramp.Ramp) bool {
	ctx := n.Ctx()

	return ctx != nil && ctx.EventsEnabled() && n.On != nil
}

// Stops returns stops in storage order.
func (w *ColorRamp) Stops() []ColorStop {
	if w == nil || w.Widget() == nil {
		return nil
	}

	out := make([]ColorStop, w.band.Count())
	for i := range out {
		pos, c, _ := ramp.Get(&w.band, i)

		out[i] = ColorStop{Pos: float64(pos), Color: c}
	}

	return out
}

// SortedStops returns stops ordered by position.
func (w *ColorRamp) SortedStops() []ColorStop {
	out := w.Stops()
	sort.SliceStable(out, func(i, j int) bool { return out[i].Pos < out[j].Pos })

	return out
}

// Active returns the active stop or a zero ColorStop if the ramp is empty.
func (w *ColorRamp) Active() ColorStop {
	if w == nil || w.band.Count() == 0 {
		return ColorStop{}
	}

	pos, c, _ := ramp.Get(&w.band, w.band.Active())

	return ColorStop{Pos: float64(pos), Color: c}
}

// Interpolation returns the name of the interpolation mode.
func (w *ColorRamp) Interpolation() string {
	if w == nil || w.Widget() == nil {
		return ""
	}

	return interpolationNames()[w.band.Interpolation()]
}

// Evaluate samples the gradient at position t.
func (w *ColorRamp) Evaluate(t float64) colors.Color {
	if w == nil || w.Widget() == nil {
		return colors.Color{}
	}

	return ramp.Evaluate(&w.band, float32(t))
}

// SetStops replaces the stops and reports the sorted stops.
func (w *ColorRamp) SetStops(stops []ColorStop) {
	if w == nil || w.Widget() == nil {
		return
	}

	setRampStops(&w.band, stops)
	w.notify()
}

// SetInterpolation selects a known interpolation and ignores unknown names.
func (w *ColorRamp) SetInterpolation(name string) {
	if w == nil || w.Widget() == nil {
		return
	}

	names := interpolationNames()
	i := slices.Index(names, name)

	if i < 0 || w.band.Interpolation() == i {
		return
	}

	if !slices.Equal(w.interpolation.Items, names) {
		w.interpolation.SetItems(names)
	}

	w.band.SetInterpolation(i)
	w.interpolation.SetValueInitial(float64(i))
	w.notify()
}

// SetActive selects the active stop by index.
func (w *ColorRamp) SetActive(i int) {
	if w != nil {
		w.band.SetActive(i)
		w.InvalidateContent()
	}
}

// SetActivePos moves the active stop, as the Pos field does.
func (w *ColorRamp) SetActivePos(pos float64) {
	if w != nil {
		w.band.SetActivePos(pos)
	}

	w.notify()
}

// SetActiveColor sets the active stop's color.
func (w *ColorRamp) SetActiveColor(c colors.Color) {
	if w != nil {
		w.band.SetActiveColor(c)
	}

	w.notify()
}

// AddStop adds a stop at the given position or halfway to the next stop.
func (w *ColorRamp) AddStop(at ...float64) {
	if w == nil || w.Widget() == nil {
		return
	}

	band := &w.band
	active := band.Active()
	pos := 0.0

	if len(at) > 0 {
		pos = at[0] // Adding a stop preserves its unclamped position.
	} else if stops := w.Stops(); len(stops) > 0 {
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
		w.notify()
	}
}

// RemoveStop removes the active stop and selects the first by position.
func (w *ColorRamp) RemoveStop() {
	if w == nil || w.Widget() == nil {
		return
	}

	band := &w.band
	fallback := band.Count() <= 1 || !uiDispatches(band)
	band.RemoveActive()

	if fallback {
		w.notify()
	}
}

func (w *ColorRamp) notify() {
	w.InvalidateContent()

	if w != nil && w.OnChange != nil {
		w.OnChange(w.SortedStops())
	}
}
