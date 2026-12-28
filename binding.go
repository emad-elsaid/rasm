// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Binding connects an embedded component to its owning widget.
type Binding struct{ owner *Base }

// OwnerBase returns the widget base bound by InitBase.
func (c *Binding) OwnerBase() *Base {
	return c.owner
}

// AttachTo binds the component during InitBase.
func (c *Binding) AttachTo(n *Base) {
	if n != nil && n.children == attachingComponents && c.owner == nil {
		c.owner = n
	}
}
