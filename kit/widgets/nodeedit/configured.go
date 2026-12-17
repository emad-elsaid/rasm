// SPDX-License-Identifier: GPL-3.0-or-later

package nodeedit

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
)

// Graph node change kinds (the kit's EV_MOVED, EV_SELECT, EV_VALUE, EV_COLLAPSE, EV_LINKS, EV_DELETE and EV_ORDER).
const (
	NodeEventMove     = 1
	NodeEventSelect   = 2
	NodeEventValue    = 3
	NodeEventCollapse = 4
	NodeEventLinks    = 10
	NodeEventDelete   = 11
	NodeEventOrder    = 12
)

// Node class header colors (userdef_default_theme.c: space_node), as upstream's NODE_CLASS_COLORS.
var nodeClassColors = map[string]string{
	"input": "#83314a", "output": "#3e232a", "shader": "#2b652b", "texture": "#79461d",
	"color": "#6e6e23", "vector": "#3c3c83", "converter": "#246283", "geometry": "#1d725e",
	"attribute": "#1d2546", "group": "#3b5959", "filter": "#412b51", "script": "#203c3c",
	"matte": "#5a3838", "distort": "#3e5a5b", "layout": "#6c696f", "pattern": "#4f4f4f",
}

// Socket is one node input or output: a name and a type; only inputs use Value (a field on an unlinked socket).
type Socket struct {
	port  *Port
	Name  string
	Type  string // float, int, bool, vector, color, ...; empty uses the fallback color
	Value *float64
}

// NodeValue is a changed socket.
type NodeValue struct {
	Index int
	Value any
}

// GraphNodeOpts is GraphNode.
type GraphNodeOpts struct {
	Inputs    []Socket
	Outputs   []Socket
	Location  [2]float64
	Width     float64    // 0 keeps upstream's 140
	Kind      string     // header color key; empty uses the fallback color
	Color     *kit.Color // overrides Kind's header color
	Collapsed bool
	Body      kit.Widget // A sole unnamed output shares the body's first row.
	OnChange  func(node *GraphNode, what string, value any)
}

// NewGraphNodeWith places the body between outputs and inputs, with fields on unlinked inputs.
func NewGraphNodeWith(title string, o GraphNodeOpts) *GraphNode {
	n := NewGraphNode()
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
	BindPorts(n, ports(o.Inputs), ports(o.Outputs))
	if o.Body != nil {
		n.Add(o.Body)
	}
	if o.OnChange != nil {
		cb := o.OnChange
		kit.On(n, kit.Handlers{ChangeArgs: func(_ kit.Widget, a, b float64) {
			switch int(a) {
			case NodeEventMove:
				x, y := n.Pos()
				cb(n, "location", [2]float64{x, y})
			case NodeEventSelect:
				cb(n, "select", b != 0)
			case NodeEventValue:
				i := int(b)
				cb(n, "value", NodeValue{Index: i, Value: GraphNodeInputValue(n, i)})
			case NodeEventCollapse:
				cb(n, "collapsed", b != 0)
			}
		}})
	}

	return n
}

func graphNodeColor(o GraphNodeOpts) [4]float32 {
	if o.Color != nil {
		return [4]float32(*o.Color)
	}
	hex, ok := nodeClassColors[o.Kind]
	if !ok {
		hex = "#4f4f4f"
	}
	c, ok := kit.ParseHex(hex, 1)
	if !ok {
		return [4]float32{0.31, 0.31, 0.31, 1}
	}

	return c
}

// graphNodeItems builds the socket list: outputs then inputs.
func graphNodeItems(o GraphNodeOpts) []string {
	items := make([]string, 0, len(o.Outputs)+len(o.Inputs))
	for _, s := range o.Outputs {
		items = append(items, "o|"+s.Name+"|"+s.Type)
	}

	for _, s := range o.Inputs {
		value := ""
		if s.Value != nil {
			if s.Type == "int" {
				value = strconv.Itoa(int(*s.Value))
			} else {
				value = fmt.Sprintf("%.3f", *s.Value)
			}
		}
		items = append(items, "i|"+s.Name+"|"+s.Type+"|"+value)
	}

	return items
}

// GraphNodeInputs counts the input sockets encoded in the node items.
func GraphNodeInputs(n *GraphNode) int {
	return encodedSocketCount(n, true)
}

// GraphNodeOutputs counts the output sockets encoded in the node items.
func GraphNodeOutputs(n *GraphNode) int {
	return encodedSocketCount(n, false)
}

func encodedSocketCount(n *GraphNode, input bool) int {
	if n == nil {
		return 0
	}
	prefix := "o|"
	if input {
		prefix = "i|"
	}
	count := 0

	for _, s := range n.Items {
		if strings.HasPrefix(s, prefix) {
			count++
		}
	}

	return count
}

// GraphNodeInputValue is upstream's Node.input_value: an int, a float or nil when the input has no field.
func GraphNodeInputValue(n *GraphNode, index int) any {
	if n == nil {
		return nil
	}
	k := 0

	for _, s := range n.Items {
		p := strings.Split(s, "|")
		if len(p) == 0 || p[0] != "i" {
			continue
		}
		if k == index {
			if len(p) < 4 || p[3] == "" {
				return nil
			}
			if p[2] == "int" {
				v, _ := strconv.Atoi(p[3])

				return v
			}
			v, _ := strconv.ParseFloat(p[3], 64)

			return v
		}
		k++
	}

	return nil
}

// NodeLink connects output Out to input In, using indices when From or To is nil.
type NodeLink struct {
	From, To           *GraphNode
	FromIndex, ToIndex int
	Out, In            int
}

// NodeEditorOpts is NodeEditor.
type NodeEditorOpts struct {
	kit.Opts
	Links    []NodeLink
	Height   *float64 // natural height in units; nil keeps the kit's 14
	OnLinks  func(links []NodeLink)
	OnDelete func(nodes []*GraphNode)
}

// NewNodeEditorWith builds the canvas and deletes selected nodes by default when OnDelete is nil.
func NewNodeEditorWith(nodes []*GraphNode, o NodeEditorOpts) *NodeEditor {
	n := NewNodeEditor()
	o.Apply(n)
	if o.Height != nil {
		n.SetHeight(float32(*o.Height))
	}

	for _, node := range nodes {
		if node != nil {
			n.Add(node)
		}
	}
	SetNodeEditorLinks(n, o.Links)
	onLinks, onDelete := o.OnLinks, o.OnDelete
	kit.On(n, kit.Handlers{
		ChangeArgs: func(_ kit.Widget, a, b float64) {
			switch int(a) {
			case NodeEventLinks:
				if onLinks != nil {
					onLinks(NodeEditorNodeLinks(n))
				}
			case NodeEventDelete:
				sel := NodeEditorSelected(n)
				if onDelete != nil {
					onDelete(sel)

					return
				}

				for _, node := range sel {
					NodeEditorRemoveNode(n, node)
				}
			}
		},
	})

	return n
}

// NodeEditorNodeLinks is upstream's NodeEditor.links.
func NodeEditorNodeLinks(n *NodeEditor) []NodeLink {
	if n == nil {
		return nil
	}
	ks := linksGet(n)

	out := make([]NodeLink, 0, len(ks))
	for _, k := range ks {
		out = append(out, NodeLink{
			From: n.node(k.From), To: n.node(k.To),
			FromIndex: k.From, ToIndex: k.To, Out: k.Out, In: k.In,
		})
	}

	return out
}

// SetNodeEditorLinks replaces the links without notifying, as upstream's links setter does.
func SetNodeEditorLinks(n *NodeEditor, links []NodeLink) {
	n.applyLinks(links, false)
}

// ReplaceLinks replaces the graph links and emits a links change event.
func (n *NodeEditor) ReplaceLinks(links []NodeLink) {
	n.applyLinks(links, true)
}

func (n *NodeEditor) applyLinks(links []NodeLink, notify bool) {
	if n == nil {
		return
	}

	indexed := make([]indexedLink, 0, len(links))
	for _, l := range links {
		f, t := l.FromIndex, l.ToIndex
		if l.From != nil {
			f = slices.Index(n.Kids, &l.From.Base)
		}
		if l.To != nil {
			t = slices.Index(n.Kids, &l.To.Base)
		}
		indexed = append(indexed, indexedLink{f, l.Out, t, l.In})
	}
	kit.Stale(n)
	linksSetEx(n, indexed, notify)
}

// NodeEditorNodes is upstream's NodeEditor.nodes, a copy of the children.
func NodeEditorNodes(n *NodeEditor) []*GraphNode {
	if n == nil || len(n.Kids) == 0 {
		return nil
	}

	nodes := make([]*GraphNode, len(n.Kids))
	for i, node := range n.nodes {
		nodes[i] = node
	}

	return nodes
}

// NodeEditorAddNode adds a node and keeps the existing links, as upstream's add_node does.
func NodeEditorAddNode(n *NodeEditor, node *GraphNode) *GraphNode {
	return NodeEditorInsert(n, -1, node)
}

// NodeEditorInsert adds a node at index and keeps the links, as upstream's insert does.
func NodeEditorInsert(n *NodeEditor, index int, node *GraphNode) *GraphNode {
	if n == nil || node == nil {
		return nil
	}
	links := NodeEditorNodeLinks(n)
	n.AddAt(node, index)
	SetNodeEditorLinks(n, links)

	return node
}

// NodeEditorReplace substitutes a node while keeping the editor links.
func NodeEditorReplace(n *NodeEditor, old, replacement *GraphNode) bool {
	if n == nil || old == nil || replacement == nil || old.Parent != &n.Base {
		return false
	}
	links := NodeEditorNodeLinks(n)
	// the slot counts the children without replacement, as Component.replace does
	index, at := -1, 0

	for _, k := range n.nodes {
		if k == replacement {
			continue
		}
		if k == old {
			index = at
		}
		at++
	}
	if index < 0 {
		return false
	}
	n.Remove(old)
	n.AddAt(replacement, index)

	for i := range links {
		if links[i].From == old {
			links[i].From = replacement
		}
		if links[i].To == old {
			links[i].To = replacement
		}
	}
	SetNodeEditorLinks(n, links)

	return true
}

// NodeEditorClear removes every node and link, as upstream's clear does.
func NodeEditorClear(n *NodeEditor) {
	if n == nil {
		return
	}

	for _, k := range NodeEditorNodes(n) {
		n.Remove(k)
	}
	SetNodeEditorLinks(n, nil)
}

// NodeEditorRemoveNode removes a node, its links with it.
func NodeEditorRemoveNode(n *NodeEditor, node *GraphNode) {
	if n == nil || node == nil || node.Parent != &n.Base {
		return
	}
	n.Remove(node)
}

// NodeEditorSelected is upstream's NodeEditor.selected.
func NodeEditorSelected(n *NodeEditor) []*GraphNode {
	if n == nil {
		return nil
	}

	out := make([]*GraphNode, 0, len(n.Kids))
	for _, k := range n.nodes {
		if k.IsSelected() {
			out = append(out, k)
		}
	}

	return out
}
