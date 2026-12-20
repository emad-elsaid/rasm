// SPDX-License-Identifier: GPL-3.0-or-later

// Package nodeeditor edits linked graph nodes on a pannable, zoomable canvas.
package nodeeditor

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
)

// NodeEditor edits linked graph nodes in a pannable, zoomable view.
type NodeEditor struct {
	rasm.Base
	Items []string
	data  nodeEdit
}

// New builds the canvas and deletes selected nodes by default when OnDelete is nil.
func New(o Opt, nodes ...*graphnode.GraphNode) *NodeEditor {
	n := &NodeEditor{data: nodeEdit{zoom: 1, panx: -1e30, pany: -1e30}}
	rasm.InitBase(n)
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
	rasm.On(n, rasm.Handlers{
		ChangeArgs: func(_ rasm.Widget, a, b float64) {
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

// Draw renders the graph clipped to the editor viewport.
func (n *NodeEditor) Draw(r *rasm.Renderer) {
	editorDraw(r, n)
}

// DrawTree draws the graph including its child nodes in a single editor pass.
func (n *NodeEditor) DrawTree(r *rasm.Renderer) {
	editorDraw(r, n)
}

// Gesture zooms around the gesture position by a factor of 1+a on magnification.
func (n *NodeEditor) Gesture(e *rasm.InputEvent, k int, a float32) int {
	return editorGesture(n, e, k, a)
}

// WidgetInfo identifies an interactive group handling buttons and drags.
func (*NodeEditor) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "nodeeditor",
		A11yRole: rasm.RoleGroup,
		Flags:    rasm.ClsInteractive | rasm.ClsButtons | rasm.ClsDrags,
	}
}

func (e *NodeEditor) node(i int) *graphnode.GraphNode {
	return e.Kids[i].Widget.(*graphnode.GraphNode)
}

func (e *NodeEditor) nodes(yield func(int, *graphnode.GraphNode) bool) {
	for i, child := range e.Kids {
		if !yield(i, child.Widget.(*graphnode.GraphNode)) {
			return
		}
	}
}
