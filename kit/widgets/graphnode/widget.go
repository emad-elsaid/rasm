// SPDX-License-Identifier: GPL-3.0-or-later

// Package graphnode provides a graph node with sockets and an optional widget body.
package graphnode

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/nodegraph"
)

// GraphNode holds sockets, a widget body and geometry in graph coordinates.
type GraphNode struct {
	kit.Base
	kit.LabelText
	kit.ColorField
	kit.Disclosure

	Items []string
	State nodegraph.State
}

// New places the body between outputs and inputs, with fields on unlinked inputs.
func New(title string, o Opt) *GraphNode {
	n := &GraphNode{}
	kit.InitBase(n, &n.LabelText, &n.ColorField, &n.Disclosure)
	n.SetLabel(title)
	n.SetColor(graphNodeColor(o))
	loc := o.Location
	n.SetPos(loc[0], loc[1])
	width := o.Width
	if width <= 0 {
		width = 140
	}
	n.SetWidth(width)
	if o.Collapsed {
		n.SetCollapsed(true)
	}
	n.SetItems(graphNodeItems(o))
	n.State.Inputs = nodegraph.Ports(o.Inputs)
	n.State.Outputs = nodegraph.Ports(o.Outputs)
	if o.Body != nil {
		n.Add(o.Body)
	}
	if o.OnChange != nil {
		cb := o.OnChange
		kit.On(n, kit.Handlers{ChangeArgs: func(_ kit.Widget, a, b float64) {
			switch int(a) {
			case nodegraph.NodeEventMove:
				x, y := n.Pos()
				cb(n, "location", [2]float64{x, y})
			case nodegraph.NodeEventSelect:
				cb(n, "select", b != 0)
			case nodegraph.NodeEventValue:
				i := int(b)
				cb(n, "value", NodeValue{Index: i, Value: GraphNodeInputValue(n, i)})
			case nodegraph.NodeEventCollapse:
				cb(n, "collapsed", b != 0)
			}
		}})
	}

	return n
}

// Destroy clears the node’s graph-specific state.
func (widget *GraphNode) Destroy() {
	widget.State = nodegraph.State{}
}

// Measure reports zero size because the editor draws nodes in graph coordinates.
func (*GraphNode) Measure(rd *kit.Renderer) (int, int) {
	return 0, 0
}

// WidgetInfo exposes the node as an accessibility group.
func (*GraphNode) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "graphnode", A11yRole: kit.RoleGroup, Flags: kit.ClsCollapsible}
}

// Accept allows one widget tree in place of kit_nodes.c's serialized controls.
func (widget *GraphNode) Accept(*kit.Base) bool {
	return len(widget.Kids) == 0
}

// Arrange places the body after the output sockets and before the inputs.
func (n *GraphNode) Arrange(rd *kit.Renderer) {
	editor := kit.As[view](n.Parent)
	body := kit.BaseOf(n.Child(0))
	if body == nil || !body.Visible() || n.Collapsed || editor == nil {
		return
	}
	s := scaleOf(editor)
	margin := kit.IRound(nodeDYS * s)
	top := nodeDY + .75*nodeDYS + float32(n.SocketCount(false))*(nodeDY+nodeItemSpacingY)
	if inlineOutput(n) {
		top = nodeDY + nodeDYS/2
	}
	h := kit.IRound(n.State.BodyHeight * s)
	prev := rd.ViewScale
	rd.ViewScale = s
	kit.Arrange(body, n.X+margin, n.Y+kit.IRound(top*s), max(0, n.W-2*margin), h, rd)
	rd.ViewScale = prev
}
