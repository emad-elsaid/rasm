// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Accessibility links a widget to its host-provided accessibility subtree.
type Accessibility struct {
	token  *byte
	Holder *Base
	Nodes  []A11yNode
}

// ID identifies an item by index or the widget itself for -1, even across context moves.
func (a *Accessibility) ID(item int) A11yID {
	if a.token == nil {
		a.token = new(byte)
	}

	return A11yID{token: a.token, item: item}
}

// Clear unlinks the widgets held by this subtree.
func (a *Accessibility) Clear() {
	for i := range a.Nodes {
		w := a.Nodes[i].Widget
		if w == nil {
			continue
		}

		if holder := w.Accessibility.Holder; holder != nil && &holder.Accessibility == a {
			w.Accessibility.Holder = nil
		}
	}

	a.Nodes = nil
}

// Release removes both directions of the widget's accessibility links.
func (a *Accessibility) Release() {
	a.Clear()

	if a.Holder != nil {
		nodes := a.Holder.Accessibility.Nodes
		for i := range nodes {
			if w := nodes[i].Widget; w != nil && &w.Accessibility == a {
				nodes[i].Widget = nil
			}
		}
	}

	a.Holder = nil
}
