// SPDX-License-Identifier: GPL-3.0-or-later

package nodeedit

import "github.com/emad-elsaid/bui-go/kit"

// NodeEditorClass returns the NodeEditor class.
func NodeEditorClass() *kit.Class { return nodeEditorClass }

// NewNodeEditor creates a NodeEditor node.
func NewNodeEditor() *kit.Node { return kit.NewNode(nodeEditorClass) }

// GraphNodeClass returns the GraphNode class.
func GraphNodeClass() *kit.Class { return graphNodeClass }

// NewGraphNode creates a GraphNode node.
func NewGraphNode() *kit.Node { return kit.NewNode(graphNodeClass) }

// RemoveGraphNode removes a node from the editor and renumbers or drops its links.
func RemoveGraphNode(editor, node *kit.Node) { editor.Remove(node) }
