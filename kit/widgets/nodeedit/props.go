// Typed setters for the graph node and node editor class properties.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package nodeedit

import "github.com/emad-elsaid/bui-go/kit"

// -- graph nodes and the node editor -----------------------------------

// GraphNodeSetPos moves a node in graph space.
func GraphNodeSetPos(n *kit.Node, x, y float64) {
	kit.SetPropNum(n, "nx", x)
	kit.SetPropNum(n, "ny", y)
}

// GraphNodeSetWidth sets a node's width.
func GraphNodeSetWidth(n *kit.Node, w float64) { kit.SetPropNum(n, "nwidth", w) }

// GraphNodeSetSelected marks a node selected.
func GraphNodeSetSelected(n *kit.Node, on bool) { kit.SetPropNum(n, "selected", kit.Btof(on)) }

// NodeEditorSetZoom sets the editor's zoom.
func NodeEditorSetZoom(n *kit.Node, z float64) { kit.SetPropNum(n, "zoom", z) }
