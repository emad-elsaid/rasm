// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

import "github.com/emad-elsaid/rasm"

// Links ties a widget to its host-provided accessibility subtree.
type Links struct {
	token  *byte
	Holder *rasm.Base
	Nodes  []Node
}

// Of returns the widget's accessibility links, creating them on first use.
func Of(n *rasm.Base) *Links {
	links, _ := n.Accessibility.(*Links)
	if links == nil {
		links = new(Links)
		n.Accessibility = links
	}

	return links
}

// ID identifies an item by index or the widget itself for -1, even across context moves.
func (a *Links) ID(item int) ID {
	if a.token == nil {
		a.token = new(byte)
	}

	return ID{token: a.token, item: item}
}

// Clear unlinks the widgets held by this subtree.
func (a *Links) Clear() {
	for i := range a.Nodes {
		w := a.Nodes[i].Widget
		if w == nil {
			continue
		}

		links := Of(w)
		if links.Holder != nil && links.Holder.Accessibility == a {
			links.Holder = nil
		}
	}

	a.Nodes = nil
}

// Release removes both directions of the widget's accessibility links.
func (a *Links) Release() {
	a.Clear()

	if a.Holder != nil {
		nodes := Of(a.Holder).Nodes
		for i := range nodes {
			if w := nodes[i].Widget; w != nil && w.Accessibility == a {
				nodes[i].Widget = nil
			}
		}
	}

	a.Holder = nil
}

// Detach removes only links crossing the boundary of the departing subtree.
func (a *Links) Detach(root *rasm.Base) {
	if a.Holder != nil && !a.Holder.IsWithin(root) {
		Of(a.Holder).unlink(root, false)
	}

	a.unlink(root, true)
}

func (a *Links) unlink(root *rasm.Base, holderInside bool) {
	for i := range a.Nodes {
		entry := &a.Nodes[i]
		if entry.Widget == nil || entry.Widget.IsWithin(root) == holderInside {
			continue
		}

		Of(entry.Widget).Holder = nil
		// Keep parent indices stable without turning the widget into a host action.
		*entry = Node{ID: entry.ID, Parent: entry.Parent}
	}
}
