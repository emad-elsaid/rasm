// The node editor: Blender's node canvas (space_node). GraphNode and
// NodeEditor map the Python components/nodes.py; the canvas lives in
// kit/nodeedit.go.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package nodes

import (
	"fmt"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/nodeedit"
	"strconv"
	"strings"

	. "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeedit"
)

// Graph node change kinds (the kit's EV_MOVED, EV_SELECT, EV_VALUE,
// EV_COLLAPSE, EV_CONTROL, EV_LINKS, EV_DELETE and EV_ORDER).
const (
	NodeEventMove     = 1
	NodeEventSelect   = 2
	NodeEventValue    = 3
	NodeEventCollapse = 4
	NodeEventControl  = 5
	NodeEventLinks    = 10
	NodeEventDelete   = 11
	NodeEventOrder    = 12
)

// Node class header colors (userdef_default_theme.c: space_node), as
// nodes.py NODE_CLASS_COLORS.
var nodeClassColors = map[string]string{
	"input": "#83314a", "output": "#3e232a", "shader": "#2b652b", "texture": "#79461d",
	"color": "#6e6e23", "vector": "#3c3c83", "converter": "#246283", "geometry": "#1d725e",
	"attribute": "#1d2546", "group": "#3b5959", "filter": "#412b51", "script": "#203c3c",
	"matte": "#5a3838", "distort": "#3e5a5b", "layout": "#6c696f", "pattern": "#4f4f4f",
}

// Socket is one node input or output: a name and a type; only inputs
// use Value (a field on an unlinked socket).
type Socket struct {
	Name  string
	Type  string // float, int, bool, vector, color, ...; "" is float
	Value *float64
}

// Control is a widget in a node's body: Kind "button", "checkbox" or
// "dropdown"; Options and Index are the dropdown's.
type Control struct {
	Kind    string
	Label   string
	Options []string
	Index   int
	Checked bool
}

// NodeValue is a changed socket or control.
type NodeValue struct {
	Index int
	Value any
}

// GraphNodeOpts is GraphNode.
type GraphNodeOpts struct {
	Inputs    []Socket
	Outputs   []Socket
	Location  [2]float64
	Width     float64 // 0 keeps Python's 140
	Kind      string  // header color key, default "converter"
	Color     *Color  // overrides Kind's header color
	Collapsed bool
	Controls  []Control
	OnChange  func(node *kit.Node, what string, value any)
	Registry  *kit.Registry // class table; nil uses kit.DefaultRegistry
}

// GraphNode is one node. A value on an unlinked input draws a field;
// the controls sit in the body between outputs and inputs.
func GraphNode(title string, o GraphNodeOpts) *kit.Node {
	n := newNode(Opts{Registry: o.Registry}, "graphnode")
	if title == "" {
		title = "Node"
	}
	n.SetLabel(title)
	n.SetColor(graphNodeColor(o))
	loc := o.Location
	SetGraphNodeLocation(n, loc[0], loc[1])
	width := o.Width
	if width <= 0 {
		width = 140
	}
	nodeedit.GraphNodeSetWidth(n, width)
	if o.Collapsed {
		n.SetCollapsed(true)
	}
	n.SetItems(graphNodeItems(o))
	if o.OnChange != nil {
		cb := o.OnChange
		On(n, Handlers{ChangeArgs: func(node *kit.Node, a, b float64) {
			switch int(a) {
			case NodeEventMove:
				x, y := nodeedit.GraphNodePos(node)
				cb(node, "location", [2]float64{x, y})
			case NodeEventSelect:
				cb(node, "select", b != 0)
			case NodeEventValue:
				i := int(b)
				cb(node, "value", NodeValue{Index: i, Value: GraphNodeInputValue(node, i)})
			case NodeEventCollapse:
				cb(node, "collapsed", b != 0)
			case NodeEventControl:
				i := int(b)
				cb(node, "control", NodeValue{Index: i, Value: GraphNodeControlValue(node, i)})
			}
		}})
	}
	return n
}

func graphNodeColor(o GraphNodeOpts) [4]float32 {
	if o.Color != nil {
		return [4]float32(*o.Color)
	}
	kind := o.Kind
	if kind == "" {
		kind = "converter"
	}
	hex, ok := nodeClassColors[kind]
	if !ok {
		hex = "#4f4f4f"
	}
	c, ok := kit.ParseHex(hex, 1)
	if !ok {
		return [4]float32{0.31, 0.31, 0.31, 1}
	}
	return c
}

// graphNodeItems is Python's Node._push_sockets: outputs, controls,
// then inputs.
func graphNodeItems(o GraphNodeOpts) []string {
	items := make([]string, 0, len(o.Outputs)+len(o.Controls)+len(o.Inputs))
	for _, s := range o.Outputs {
		items = append(items, "o|"+s.Name+"|"+sockType(s.Type))
	}
	for _, c := range o.Controls {
		label := c.Label
		switch c.Kind {
		case "button":
			items = append(items, "b|"+label)
		case "checkbox":
			items = append(items, fmt.Sprintf("c|%s|%d", label, int(onOff(c.Checked))))
		case "dropdown":
			idx := c.Index
			if idx < 0 {
				idx = 0
			}
			if n := len(c.Options); idx > n-1 {
				idx = n - 1
			}
			if idx < 0 {
				idx = 0
			}
			items = append(items, fmt.Sprintf("d|%s|%d|%s", label, idx, strings.Join(c.Options, ";")))
		}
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
		items = append(items, "i|"+s.Name+"|"+sockType(s.Type)+"|"+value)
	}
	return items
}

func sockType(t string) string {
	if t == "" {
		return "float"
	}
	return t
}

// GraphNodeLocation is Python's Node.location.
func GraphNodeLocation(n *kit.Node) [2]float64 {
	if n == nil {
		return [2]float64{}
	}
	x, y := nodeedit.GraphNodePos(n)
	return [2]float64{x, y}
}

// SetGraphNodeLocation moves the node.
func SetGraphNodeLocation(n *kit.Node, x, y float64) {
	if n == nil {
		return
	}
	nodeedit.GraphNodeSetPos(n, x, y)
}

// GraphNodeSelected is Python's Node.selected.
func GraphNodeSelected(n *kit.Node) bool {
	return n != nil && n.Flags&kit.NFSelected != 0
}

// SetGraphNodeSelected selects or deselects the node.
func SetGraphNodeSelected(n *kit.Node, v bool) {
	if n != nil {
		nodeedit.GraphNodeSetSelected(n, v)
	}
}

// GraphNodeCollapsed is Python's Node.collapsed.
func GraphNodeCollapsed(n *kit.Node) bool {
	return n != nil && nodeedit.GraphNodeCollapsed(n)
}

// SetGraphNodeCollapsed folds or opens the node.
func SetGraphNodeCollapsed(n *kit.Node, v bool) {
	if n != nil {
		n.SetCollapsed(v)
	}
}

// GraphNodeInputs and GraphNodeOutputs count the sockets encoded in the
// node's items.
func GraphNodeInputs(n *kit.Node) int  { return sockCount(n, true) }
func GraphNodeOutputs(n *kit.Node) int { return sockCount(n, false) }

func sockCount(n *kit.Node, input bool) int {
	if n == nil {
		return 0
	}
	prefix := "o|"
	if input {
		prefix = "i|"
	}
	count := 0
	for _, s := range n.Items.V {
		if strings.HasPrefix(s, prefix) {
			count++
		}
	}
	return count
}

// GraphNodeInputValue is Python's Node.input_value: an int, a float or
// nil when the input has no field.
func GraphNodeInputValue(n *kit.Node, index int) any {
	if n == nil {
		return nil
	}
	k := 0
	for _, s := range n.Items.V {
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

// GraphNodeControlValue is Python's Node.control_value: nil (a button),
// a bool (a checkbox) or the chosen option's index (a dropdown).
func GraphNodeControlValue(n *kit.Node, index int) any {
	if n == nil {
		return nil
	}
	k := 0
	for _, s := range n.Items.V {
		p := strings.Split(s, "|")
		if len(p) == 0 {
			continue
		}
		switch p[0] {
		case "b", "c", "d":
			if p[0] != "b" && len(p) < 3 {
				continue // malformed item: no value field
			}
			if k == index {
				switch p[0] {
				case "b":
					return nil
				case "c":
					v, _ := strconv.Atoi(p[2])
					return v != 0
				default:
					v, _ := strconv.Atoi(p[2])
					return v
				}
			}
			k++
		}
	}
	return nil
}

// NodeLink is one graph link: From/To name nodes (nil falls back to
// FromIndex/ToIndex), Out an output socket and In an input socket.
type NodeLink struct {
	From, To           *kit.Node
	FromIndex, ToIndex int
	Out, In            int
}

// NodeEditorOpts is NodeEditor.
type NodeEditorOpts struct {
	Opts
	Links    []NodeLink
	Height   *float64 // natural height in units; nil keeps the kit's 14
	OnLinks  func(links []NodeLink)
	OnDelete func(nodes []*kit.Node)
}

// NodeEditor is Blender's node canvas. OnLinks runs after the user
// links, relinks or cuts; OnDelete asks to delete the selection, and a
// nil OnDelete removes the nodes, as Python does.
func NodeEditor(nodes []*kit.Node, o NodeEditorOpts) *kit.Node {
	n := newNode(o.Opts, "nodeeditor")
	o.Opts.Apply(n)
	if o.Height != nil {
		n.SetHeight(float32(*o.Height))
	}
	for _, node := range nodes {
		if node != nil {
			n.Add(node)
		}
	}
	setNodeEditorLinks(n, o.Links)
	OnLinks, OnDelete := o.OnLinks, o.OnDelete
	On(n, Handlers{
		ChangeArgs: func(n *kit.Node, a, b float64) {
			switch int(a) {
			case NodeEventLinks:
				if OnLinks != nil {
					OnLinks(NodeEditorLinks(n))
				}
			case NodeEventDelete:
				sel := NodeEditorSelected(n)
				if OnDelete != nil {
					OnDelete(sel)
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

// NodeEditorLinks is Python's NodeEditor.links.
func NodeEditorLinks(n *kit.Node) []NodeLink {
	if n == nil {
		return nil
	}
	ks := nodeedit.NodeEditorLinks(n)
	out := make([]NodeLink, 0, len(ks))
	for _, k := range ks {
		out = append(out, NodeLink{
			From: kitNodeAt(n, k.From), To: kitNodeAt(n, k.To),
			FromIndex: k.From, ToIndex: k.To, Out: k.Out, In: k.In,
		})
	}
	return out
}

// SetNodeEditorLinks replaces the links without notifying, as Python's
// links setter does.
func SetNodeEditorLinks(n *kit.Node, links []NodeLink) {
	setNodeEditorLinks(n, links)
}

func setNodeEditorLinks(n *kit.Node, links []NodeLink) {
	if n == nil {
		return
	}
	encoded := make([]string, 0, len(links))
	for _, l := range links {
		f, t := l.FromIndex, l.ToIndex
		if l.From != nil {
			f = kitNodeIndex(n, l.From)
		}
		if l.To != nil {
			t = kitNodeIndex(n, l.To)
		}
		if f < 0 || t < 0 || f >= len(n.Kids) || t >= len(n.Kids) {
			continue
		}
		encoded = append(encoded, fmt.Sprintf("%d %d %d %d", f, l.Out, t, l.In))
	}
	n.SetItems(encoded)
}

func kitNodeAt(n *kit.Node, i int) *kit.Node {
	if n != nil && i >= 0 && i < len(n.Kids) {
		return n.Kids[i]
	}
	return nil
}

func kitNodeIndex(n *kit.Node, node *kit.Node) int {
	if n != nil {
		for i, k := range n.Kids {
			if k == node {
				return i
			}
		}
	}
	return -1
}

// NodeEditorNodes is Python's NodeEditor.nodes, a copy of the children.
func NodeEditorNodes(n *kit.Node) []*kit.Node {
	if n == nil {
		return nil
	}
	return append([]*kit.Node(nil), n.Kids...)
}

// NodeEditorAddNode adds a node and keeps the existing links, as Python's
// add_node does.
func NodeEditorAddNode(n, node *kit.Node) *kit.Node {
	if n == nil || node == nil {
		return nil
	}
	links := NodeEditorLinks(n)
	n.Add(node)
	setNodeEditorLinks(n, links)
	return node
}

// NodeEditorInsert adds a node at index and keeps the links, as Python's
// insert does.
func NodeEditorInsert(n *kit.Node, index int, node *kit.Node) *kit.Node {
	if n == nil || node == nil {
		return nil
	}
	links := NodeEditorLinks(n)
	n.AddAt(node, index)
	setNodeEditorLinks(n, links)
	return node
}

// NodeEditorReplace puts new in old's place, keeping the links, as
// Python's replace does.
func NodeEditorReplace(n, old, new *kit.Node) bool {
	if n == nil || old == nil || new == nil || old.Parent != n {
		return false
	}
	links := NodeEditorLinks(n)
	// the slot counts the children without new, as Component.replace does
	index, at := -1, 0
	for _, k := range n.Kids {
		if k == new {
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
	n.AddAt(new, index)
	setNodeEditorLinks(n, links)
	return true
}

// NodeEditorClear removes every node and link, as Python's clear does.
func NodeEditorClear(n *kit.Node) {
	if n == nil {
		return
	}
	for _, k := range append([]*kit.Node(nil), n.Kids...) {
		n.Remove(k)
	}
	setNodeEditorLinks(n, nil)
}

// NodeEditorRemoveNode removes a node, its links with it.
func NodeEditorRemoveNode(n, node *kit.Node) {
	if n == nil || node == nil || node.Parent != n {
		return
	}
	links := NodeEditorLinks(n)
	n.Remove(node)
	setNodeEditorLinks(n, links)
}

// NodeEditorSelected is Python's NodeEditor.selected.
func NodeEditorSelected(n *kit.Node) []*kit.Node {
	if n == nil {
		return nil
	}
	out := make([]*kit.Node, 0, len(n.Kids))
	for _, k := range n.Kids {
		if k.Flags&kit.NFSelected != 0 {
			out = append(out, k)
		}
	}
	return out
}

// NodeEditorZoom is Python's NodeEditor.zoom.
func NodeEditorZoom(n *kit.Node) float64 {
	if n == nil {
		return 0
	}
	return nodeedit.NodeEditorZoom(n)
}

// SetNodeEditorZoom sets the canvas zoom.
func SetNodeEditorZoom(n *kit.Node, z float64) {
	if n != nil {
		nodeedit.NodeEditorSetZoom(n, z)
	}
}

// NodeEditorViewAll frames every node.
func NodeEditorViewAll(n *kit.Node) {
	if n != nil {
		nodeedit.NodeEditorViewAll(n)
	}
}
