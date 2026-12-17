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
func GraphNodeSetWidth(n *kit.Node, w float64) {
	kit.SetPropNum(n, "nwidth", w)
}

// GraphNodeSetSelected marks a node selected.
func GraphNodeSetSelected(n *kit.Node, on bool) {
	kit.SetPropNum(n, "selected", kit.Btof(on))
}

// NodeEditorSetZoom sets the editor's zoom.
func NodeEditorSetZoom(n *kit.Node, z float64) {
	kit.SetPropNum(n, "zoom", z)
}

// NodeEditorSetActive marks a graph node active.
func NodeEditorSetActive(n *kit.Node, on bool) {
	kit.SetPropNum(n, "active", kit.Btof(on))
}

// NodeEditorSetPan moves the editor's view.
func NodeEditorSetPan(n *kit.Node, x, y float64) {
	kit.SetPropNum(n, "panx", x)
	kit.SetPropNum(n, "pany", y)
}

// GraphNodePos is a graph node's position.
func GraphNodePos(n *kit.Node) (x, y float64) {
	if n == nil {
		return 0, 0
	}

	return kit.GetPropNum(n, "nx"), kit.GetPropNum(n, "ny")
}

// GraphNodeSelected reports the node's selection.
func GraphNodeSelected(n *kit.Node) bool {
	if n == nil {
		return false
	}

	return kit.GetPropNum(n, "selected") != 0
}

// GraphNodeActive reports the node's active state.
func GraphNodeActive(n *kit.Node) bool {
	if n == nil {
		return false
	}

	return kit.GetPropNum(n, "active") != 0
}

// GraphNodeCollapsed reports the node's collapsed state.
func GraphNodeCollapsed(n *kit.Node) bool {
	if n == nil {
		return false
	}

	return kit.GetPropNum(n, "collapsed") != 0
}

// NodeEditorZoom is the editor's zoom factor.
func NodeEditorZoom(n *kit.Node) float64 {
	if n == nil {
		return 0
	}

	return kit.GetPropNum(n, "zoom")
}

// NodeEditorPan is the editor's pan offset.
func NodeEditorPan(n *kit.Node) (x, y float64) {
	return kit.GetPropNum(n, "panx"), kit.GetPropNum(n, "pany")
}
