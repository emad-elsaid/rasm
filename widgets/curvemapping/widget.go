// SPDX-License-Identifier: GPL-3.0-or-later

// Package curvemapping edits points on one or more curve channels.
package curvemapping

import (
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/curve"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// CurvePoint is one point of a curve channel.
type CurvePoint struct {
	X, Y float64
}

// CurveMapping edits one channel at a time in a shared curve graph.
type CurveMapping struct {
	Initial  []CurvePoint
	Channels []string
	OnChange func(string, []CurvePoint)
	rasm.Base
	layout   flex.Layout
	tools    row.Row
	selector enum.Enum
	reset    button.Button
	graph    curve.Curve
}

func fallbackCurvePoints() []CurvePoint {
	return []CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}
}

// MaxCurveChannels is the toolkit curve's channel capacity; extra names are dropped.
const MaxCurveChannels = 4

// Init binds the curvemapping at its final address.
func (w *CurveMapping) Init() {
	if w.Widget() != nil {
		return
	}

	if len(w.Channels) == 0 {
		w.Channels = []string{"C"}
	} else {
		w.Channels = slices.Clone(w.Channels[:min(len(w.Channels), MaxCurveChannels)])
	}

	w.reset = button.Button{
		Icon: icons.LoopBack(), Tooltip: tooltip.Text("Reset the curve"),
		OnClick: func() { CurveReset(w) },
	}

	if len(w.Channels) > 1 {
		w.selector = enum.Enum{
			Items:    w.Channels,
			OnChange: func(string) { w.graph.SetChannel(int(w.selector.Value)) },
		}
		w.tools.Content = []rasm.Widget{&w.selector, &w.reset}
	} else {
		w.tools.Content = []rasm.Widget{&w.reset}
	}

	w.graph.HeightUnits = w.HeightUnits
	w.layout.Direction = flex.Column
	w.layout.Bind(w, nil)
	w.tools.SetItem(&w.reset, flex.Item{AutoStart: true})
	w.graph.SetChannelCount(len(w.Channels))

	if w.Initial != nil {
		for ch := range w.Channels {
			writeCurveChannel(&w.graph, ch, w.Initial)
		}

		w.Initial = nil
	}

	rasm.On(&w.graph, rasm.Handlers{Change: func(rasm.Widget) { w.notify() }})
}

// ChildCount includes the toolbar and the graph.
func (*CurveMapping) ChildCount() int {
	return 2
}

// Child returns the toolbar or the graph in display order.
func (w *CurveMapping) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.tools
	case 1:
		return &w.graph
	}

	return nil
}

// Measure returns the preferred size of the controls.
func (w *CurveMapping) Measure(rd *rasm.Renderer) (width, height float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *CurveMapping) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
}

// Detached clears the removed control's layout rules and cached size.
func (w *CurveMapping) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// WidgetInfo identifies the curvemapping composite.
func (*CurveMapping) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "curvemapping"}
}

// CurveChannels returns the channel names in tab order.
func CurveChannels(n *CurveMapping) []string {
	if n != nil && len(n.Channels) > 0 {
		return append([]string(nil), n.Channels...)
	}

	return []string{"C"}
}

// CurveChannel returns the active channel name.
func CurveChannel(n *CurveMapping) string {
	if n == nil || len(n.Channels) == 0 {
		return "C"
	}

	i := n.graph.Channel()

	return n.Channels[max(0, min(i, len(n.Channels)-1))]
}

// SetCurveChannel shows a channel by name; an unknown name is a no-op.
func SetCurveChannel(n *CurveMapping, name string) {
	if n == nil {
		return
	}

	i := slices.Index(n.Channels, name)
	if i < 0 {
		return
	}

	n.graph.SetChannel(i)

	if n.selector.Widget() != nil {
		n.selector.SetValueInitial(float64(i))
	}
}

// CurvePoints returns the current channel’s points in storage order.
func CurvePoints(n *CurveMapping) []CurvePoint {
	if n == nil || n.Widget() == nil {
		return nil
	}

	return curvePointsAt(&n.graph, n.graph.Channel())
}

// CurvePointsFor returns channel's points, or nil for an unknown channel.
func CurvePointsFor(n *CurveMapping, channel string) []CurvePoint {
	if n == nil || n.Widget() == nil {
		return nil
	}

	if i := slices.Index(n.Channels, channel); i >= 0 {
		return curvePointsAt(&n.graph, i)
	}

	return nil
}

// curvePointsAt reads one channel.
func curvePointsAt(g *curve.Curve, ch int) []CurvePoint {
	count := curve.Count(g, ch)

	out := make([]CurvePoint, count)
	for i := range out {
		xy, _ := curve.Get(g, ch, i)

		out[i] = CurvePoint{X: float64(xy[0]), Y: float64(xy[1])}
	}

	return out
}

// writeCurveChannel writes one channel without notifying.
func writeCurveChannel(g *curve.Curve, ch int, points []CurvePoint) {
	xy := make([][2]float32, len(points))
	for i, p := range points {
		xy[i] = [2]float32{float32(p.X), float32(p.Y)}
	}

	curve.Set(g, ch, xy, len(xy))
}

// SetCurvePoints replaces the current channel's points and reports them.
func SetCurvePoints(n *CurveMapping, points []CurvePoint) {
	if n == nil || n.Widget() == nil {
		return
	}

	writeCurveChannel(&n.graph, n.graph.Channel(), points)
	n.notify()
}

// SetCurvePointsFor replaces a named channel's points.
func SetCurvePointsFor(n *CurveMapping, channel string, points []CurvePoint) {
	if n == nil || n.Widget() == nil {
		return
	}

	if i := slices.Index(n.Channels, channel); i >= 0 {
		writeCurveChannel(&n.graph, i, points)
	}
}

// CurveEvaluate samples the active channel at x.
func CurveEvaluate(n *CurveMapping, x float64) float64 {
	if n == nil || n.Widget() == nil {
		return 0
	}

	return float64(curve.Evaluate(&n.graph, n.graph.Channel(), float32(x)))
}

// CurveEvaluateChannel samples the named channel at x.
func CurveEvaluateChannel(n *CurveMapping, channel string, x float64) float64 {
	if n == nil || n.Widget() == nil {
		return 0
	}

	if i := slices.Index(n.Channels, channel); i >= 0 {
		return float64(curve.Evaluate(&n.graph, i, float32(x)))
	}

	return 0
}

func (w *CurveMapping) notify() {
	if w != nil && w.OnChange != nil {
		w.OnChange(CurveChannel(w), CurvePoints(w))
	}
}

// CurveReset restores the active channel to the line from (0,0) to (1,1).
func CurveReset(n *CurveMapping) {
	SetCurvePoints(n, fallbackCurvePoints())
}

// CurveRemoveSelected removes the selected control point from the active channel.
func CurveRemoveSelected(n *CurveMapping) {
	if n != nil && n.Widget() != nil {
		n.graph.RemoveSelected()
	}
}
