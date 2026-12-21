// SPDX-License-Identifier: GPL-3.0-or-later

package graphnode

import (
	"github.com/emad-elsaid/rasm"
)

// SetItems replaces the encoded sockets in display order.
func (n *GraphNode) SetItems(items []string) {
	rasm.Stale(n)

	n.Items = append([]string(nil), items...)
	rasm.Relayout(n)
	rasm.Invalidate(n)
}

// Pos returns the node's graph coordinates.
func (n *GraphNode) Pos() (x, y float64) {
	if n == nil {
		return 0, 0
	}

	return float64(n.State.X), float64(n.State.Y)
}

// SetPos moves the node in graph space.
func (n *GraphNode) SetPos(x, y float64) {
	if n == nil {
		return
	}

	n.State.X, n.State.Y = float32(x), float32(y)
	n.geometryChanged()
}

// Width returns the node's width in graph units.
func (n *GraphNode) Width() float64 {
	return float64(n.State.Width)
}

// SetWidth clamps the width to at least 40 graph units.
func (n *GraphNode) SetWidth(width float64) {
	if n == nil {
		return
	}

	n.State.Width = max(40, float32(width))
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
	return n != nil && n.State.Selected
}

// SetSelected changes selection without changing the active node.
func (n *GraphNode) SetSelected(on bool) {
	if n == nil {
		return
	}

	rasm.Stale(n)

	n.State.Selected = on
	rasm.Invalidate(n.Parent)
}

// Active reports whether the node is active.
func (n *GraphNode) Active() bool {
	return n != nil && n.State.Active
}

// SetActive changes the active highlight independently of selection.
func (n *GraphNode) SetActive(on bool) {
	if n == nil {
		return
	}

	rasm.Stale(n)

	n.State.Active = on
	rasm.Invalidate(n.Parent)
}

func (n *GraphNode) geometryChanged() {
	rasm.Stale(n)

	if n.Parent != nil {
		rasm.Invalidate(n.Parent)
		rasm.Relayout(n.Parent)
	}
}
