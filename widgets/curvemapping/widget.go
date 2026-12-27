// SPDX-License-Identifier: GPL-3.0-or-later

// Package curvemapping edits points on one or more curve channels.
package curvemapping

import (
	"slices"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/curve"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/separator"
)

// CurvePoint is one point of a curve channel.
type CurvePoint struct {
	X, Y float64
}

// CurveMapping edits one channel at a time in a shared curve graph.
type CurveMapping struct {
	Initial []CurvePoint
	rasm.Base
	layout   flex.Layout
	graph    *curve.Curve
	selector *enum.Enum
	Channels []string
	OnChange func(string, []CurvePoint)
}

func fallbackCurvePoints() []CurvePoint {
	return []CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}
}

// MaxCurveChannels is the toolkit curve's channel capacity; extra names are dropped.
const MaxCurveChannels = 4

// Init binds the curvemapping at its final address.
func (root *CurveMapping) Init() {
	if root.Widget != nil {
		return
	}

	points := root.Initial
	root.Initial = nil
	if points == nil {
		points = fallbackCurvePoints()
	}

	channels := root.Channels
	if len(channels) == 0 {
		channels = []string{"C"}
	}

	if len(channels) > MaxCurveChannels {
		channels = channels[:MaxCurveChannels]
	}

	graph := rasm.Init(&curve.Curve{})
	if root.HeightUnits != 0 {
		graph.SetHeight(root.HeightUnits)
	}

	graph.SetChannelCount(len(channels))

	for ch := range channels {
		writeCurveChannel(graph, ch, points)
	}

	root.graph, root.Channels = graph, slices.Clone(channels)

	var first rasm.Widget

	if len(channels) > 1 {
		root.selector = rasm.Init(&enum.Enum{Items: channels, Initial: channels[0]})
		first = root.selector
	} else {
		first = rasm.Init(&separator.Separator{Factor: 1.0})
	}

	reset := button.New("", button.Opt{
		Icon: icons.LoopBack(), Tooltip: tooltip.Text("Reset the curve"),
	})
	tools := rasm.Init(&row.Row{Items: []flex.Item{flex.Portion(1), {}}, Content: []rasm.Widget{first, reset}})
	options := flex.Layout{Direction: flex.Column}
	root.layout = options
	root.layout.Bind(root, []rasm.Widget{tools, graph})

	if selector := root.selector; selector != nil {
		rasm.On(selector, rasm.Handlers{Change: func(rasm.Widget) {
			graph.SetChannel(int(selector.Value))
		}})
	}

	rasm.On(reset, rasm.Handlers{Click: func() { CurveReset(root) }})
	rasm.On(graph, rasm.Handlers{Change: func(rasm.Widget) { root.notify() }})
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

	return curvePointsAt(g, g.Channel())
}

// CurvePointsFor returns channel's points, or nil for an unknown channel.
func CurvePointsFor(n *CurveMapping, channel string) []CurvePoint {
	if n == nil || n.graph == nil {
		return nil
	}

	if i := slices.Index(n.Channels, channel); i >= 0 {
		return curvePointsAt(n.graph, i)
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
	if g == nil {
		return
	}

	xy := make([][2]float32, len(points))
	for i, p := range points {
		xy[i] = [2]float32{float32(p.X), float32(p.Y)}
	}

	curve.Set(g, ch, xy, len(xy))
}

// SetCurvePoints replaces the current channel's points and reports them.
func SetCurvePoints(n *CurveMapping, points []CurvePoint) {
	if n == nil || n.graph == nil {
		return
	}

	g := n.graph
	writeCurveChannel(g, g.Channel(), points)
	n.notify()
}

// SetCurvePointsFor replaces a named channel's points.
func SetCurvePointsFor(n *CurveMapping, channel string, points []CurvePoint) {
	if n == nil {
		return
	}

	if i := slices.Index(n.Channels, channel); i >= 0 {
		writeCurveChannel(n.graph, i, points)
	}
}

// CurveEvaluate samples the active channel at x.
func CurveEvaluate(n *CurveMapping, x float64) float64 {
	if n == nil || n.graph == nil {
		return 0
	}

	g := n.graph

	return float64(curve.Evaluate(g, g.Channel(), float32(x)))
}

// CurveEvaluateChannel samples the named channel at x.
func CurveEvaluateChannel(n *CurveMapping, channel string, x float64) float64 {
	if n == nil || n.graph == nil {
		return 0
	}

	if i := slices.Index(n.Channels, channel); i >= 0 {
		return float64(curve.Evaluate(n.graph, i, float32(x)))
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
	if n == nil || n.graph == nil {
		return
	}

	g := n.graph
	writeCurveChannel(g, g.Channel(), fallbackCurvePoints())
	n.notify()
}

// CurveRemoveSelected removes the selected control point from the active channel.
func CurveRemoveSelected(n *CurveMapping) {
	if n != nil && n.graph != nil {
		n.graph.RemoveSelected()
	}
}
