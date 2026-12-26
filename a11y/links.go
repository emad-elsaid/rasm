// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

// Links ties a widget to its host-provided accessibility subtree.
type Links struct {
	token  *byte
	Holder Source
	Nodes  []Node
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

		links := w.A11yLinks()
		if links.Holder != nil && links.Holder.A11yLinks() == a {
			links.Holder = nil
		}
	}

	a.Nodes = nil
}

// Release removes both directions of the widget's accessibility links.
func (a *Links) Release() {
	a.Clear()

	if a.Holder != nil {
		nodes := a.Holder.A11yLinks().Nodes
		for i := range nodes {
			if w := nodes[i].Widget; w != nil && w.A11yLinks() == a {
				nodes[i].Widget = nil
			}
		}
	}

	a.Holder = nil
}

// Detach removes only links crossing the boundary of the departing subtree.
func (a *Links) Detach(root Source) {
	if a.Holder != nil && !within(a.Holder, root) {
		a.Holder.A11yLinks().unlink(root, false)
	}

	a.unlink(root, true)
}

func (a *Links) unlink(root Source, holderInside bool) {
	for i := range a.Nodes {
		entry := &a.Nodes[i]
		if entry.Widget == nil || within(entry.Widget, root) == holderInside {
			continue
		}

		entry.Widget.A11yLinks().Holder = nil
		// Keep parent indices stable without turning the widget into a host action.
		*entry = Node{ID: entry.ID, Parent: entry.Parent}
	}
}
