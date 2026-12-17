// SPDX-License-Identifier: GPL-3.0-or-later

package nodeedit

import "github.com/emad-elsaid/bui-go/kit"

// NewNodeEditor creates a NodeEditor node.
func NewNodeEditor() *NodeEditor {
	w := &NodeEditor{}
	kit.InitBase(w)
	w.data = nodeEdit{zoom: 1, panx: -1e30, pany: -1e30}

	return w
}

// NewGraphNode creates a GraphNode node.
func NewGraphNode() *GraphNode {
	w := &GraphNode{}
	kit.InitBase(w)
	w.data.width = 140 // the default node width
	w.Color = [4]float32{0.18, 0.18, 0.18, 1}

	return w
}

// RemoveGraphNode removes a node from the editor and renumbers or drops its links.
func RemoveGraphNode(editor, node *kit.Node) {
	editor.Remove(node)
}
