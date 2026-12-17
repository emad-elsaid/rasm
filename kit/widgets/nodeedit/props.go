// SPDX-License-Identifier: GPL-3.0-or-later

package nodeedit

import "github.com/emad-elsaid/bui-go/kit"

// SetItems replaces the encoded sockets in display order.
func (n *GraphNode) SetItems(items []string) {
	kit.Stale(n)
	n.Items = append([]string(nil), items...)
	kit.Relayout(n)
	kit.Invalidate(n)
}

// Pos returns the node's graph coordinates.
func (n *GraphNode) Pos() (x, y float64) {
	if n == nil {
		return 0, 0
	}

	return float64(n.data.x), float64(n.data.y)
}

// SetPos moves the node in graph space.
func (n *GraphNode) SetPos(x, y float64) {
	if n == nil {
		return
	}
	n.data.x, n.data.y = float32(x), float32(y)
	n.geometryChanged()
}

// Width returns the node's width in graph units.
func (n *GraphNode) Width() float64 {
	return float64(n.data.width)
}

// SetWidth clamps the width to at least 40 graph units.
func (n *GraphNode) SetWidth(width float64) {
	if n == nil {
		return
	}
	n.data.width = max(40, float32(width))
	n.geometryChanged()
}

// SetCollapsed folds or opens the node, ignoring a nil receiver.
func (n *GraphNode) SetCollapsed(on bool) {
	if n != nil {
		n.Disclosure.SetCollapsed(on)
	}
}

// IsSelected reports graph selection to the widget renderer.
func (n *GraphNode) IsSelected() bool {
	return n != nil && n.data.selected
}

// SetSelected changes selection without changing the active node.
func (n *GraphNode) SetSelected(on bool) {
	if n == nil {
		return
	}
	kit.Stale(n)
	n.data.selected = on
	kit.Invalidate(n.Parent)
}

// Active reports whether the node is active.
func (n *GraphNode) Active() bool {
	return n != nil && n.data.active
}

// SetActive changes the active highlight independently of selection.
func (n *GraphNode) SetActive(on bool) {
	if n == nil {
		return
	}
	kit.Stale(n)
	n.data.active = on
	kit.Invalidate(n.Parent)
}

func (n *GraphNode) geometryChanged() {
	kit.Stale(n)
	if n.Parent != nil {
		kit.Invalidate(n.Parent)
		kit.Relayout(n.Parent)
	}
}

// Zoom returns the editor's zoom factor.
func (e *NodeEditor) Zoom() float64 {
	if e == nil {
		return 0
	}

	return float64(e.data.zoom)
}

// SetZoom clamps the zoom factor to [0.09, 2.31].
func (e *NodeEditor) SetZoom(z float64) {
	if e == nil {
		return
	}
	e.data.zoom = kit.ClampF(float32(z), 0.09, 2.31)
	kit.Relayout(e)
	kit.Invalidate(e)
}

// Pan returns the editor's pan offsets in pixels.
func (e *NodeEditor) Pan() (x, y float64) {
	if e == nil {
		return 0, 0
	}

	return float64(e.data.panx), float64(e.data.pany)
}

// SetPan sets the editor's pan offsets in pixels.
func (e *NodeEditor) SetPan(x, y float64) {
	if e == nil {
		return
	}
	e.data.panx, e.data.pany = float32(x), float32(y)
	kit.Relayout(e)
	kit.Invalidate(e)
}

// ViewAll frames every node in the viewport.
func (e *NodeEditor) ViewAll() {
	if e == nil {
		return
	}
	viewAll(e)
	kit.Relayout(e)
	kit.Invalidate(e)
}
