// SPDX-License-Identifier: GPL-3.0-or-later

// Package curvemapping edits points on one or more curve channels.
package curvemapping

import (
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/curve"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
)

// CurvePoint is one point of a curve channel.
type CurvePoint struct {
	X, Y float64
}

// CurveMapping edits one channel at a time in a shared curve graph.
type CurveMapping struct {
	column.Column
	graph    *curve.Curve
	selector *enum.Enum
	channels []string
	onChange func(string, []CurvePoint)
}

// fallbackCurvePoints is upstream's default identity curve.
func fallbackCurvePoints() []CurvePoint {
	return []CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}
}

// MaxCurveChannels is the kit curve's channel capacity; extra names are dropped.
const MaxCurveChannels = 4

// New creates a point editor with tabs for multiple channels.
func New(points []CurvePoint, o Opt) *CurveMapping {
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

	graph := curve.New()
	if o.Height != nil {
		graph.SetHeight(float32(*o.Height))
	}
	curve.CurveSetChannelCount(graph, len(channels))

	for ch := range channels {
		writeCurveChannel(graph, ch, points)
	}

	root := &CurveMapping{graph: graph, channels: append([]string(nil), channels...), onChange: o.OnChange}
	var first kit.Widget
	if len(channels) > 1 {
		root.selector = enum.New("", channels, channels[0], enum.Opt{
			Weight: 4,
		})
		first = root.selector
	} else {
		first = separator.New(separator.Opt{Factor: new(1.0), Weight: 4})
	}
	reset := button.New("", button.Opt{
		Icon: "LOOP_BACK", Fixed: true, Desc: "Reset the curve",
	})
	tools := row.New(row.Opt{}, first, reset)
	kit.InitStack(root, o.StackOpt, []kit.Widget{tools, graph})

	if enum := root.selector; enum != nil {
		kit.On(enum, kit.Handlers{Change: func(kit.Widget) {
			curve.CurveSetChannel(graph, int(enum.Value))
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
	i := curve.CurveChannel(n.graph)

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
	curve.CurveSetChannel(n.graph, i)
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

	return curvePointsAt(g, curve.CurveChannel(g))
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
func curvePointsAt(g *curve.Curve, ch int) []CurvePoint {
	count := curve.CurveCount(g, ch)

	out := make([]CurvePoint, count)
	for i := range out {
		xy, _ := curve.CurveGet(g, ch, i)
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
	curve.CurveSet(g, ch, xy, len(xy))
}

// SetCurvePoints replaces the current channel's points and reports them.
func SetCurvePoints(n *CurveMapping, points []CurvePoint) {
	if n == nil || n.graph == nil {
		return
	}
	g := n.graph
	writeCurveChannel(g, curve.CurveChannel(g), points)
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

	return float64(curve.CurveEvaluate(g, curve.CurveChannel(g), float32(x)))
}

// CurveEvaluateChannel is upstream's evaluate(x, channel).
func CurveEvaluateChannel(n *CurveMapping, channel string, x float64) float64 {
	if n == nil || n.graph == nil {
		return 0
	}
	if i := slices.Index(n.channels, channel); i >= 0 {
		return float64(curve.CurveEvaluate(n.graph, i, float32(x)))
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
	writeCurveChannel(g, curve.CurveChannel(g), fallbackCurvePoints())
	n.notify()
}

// CurveRemoveSelected is upstream's remove_selected.
func CurveRemoveSelected(n *CurveMapping) {
	if n != nil && n.graph != nil {
		curve.CurveRemoveSelected(n.graph)
	}
}
