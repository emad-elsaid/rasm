// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Container grants an ordinary dynamic owner the ability to reparent and reorder children.
type Container struct{ binding Binding }

type mixedMembers struct{ *Binding }

func (m mixedMembers) AttachTo(n *Base) {
	if n == nil || n.children != attachingComponents || m.owner != nil {
		return
	}

	m.owner = n
	if n.list == nil {
		n.list = &ChildList{owner: n}
	}
}

// Component supplies the binding for InitBase without making the widget itself a component.
func (c *Container) Component() Component {
	return &c.binding
}

// Mixed binds movable members alongside fixed fields in the owner's declared child order.
func (c *Container) Mixed() Component {
	return mixedMembers{&c.binding}
}

// Members returns the ordinary children, excluding fixed fields and owner-managed lists.
func (c *Container) Members() *ChildList {
	if n := c.binding.owner; n != nil && !n.managed {
		return n.list
	}

	return nil
}

// ChildRevision changes when the container adds, removes or reorders children.
func (c *Container) ChildRevision() uint64 {
	if members := c.Members(); members != nil {
		return members.revision
	}

	return 0
}

// Add appends a child, moving it from its previous parent if necessary.
func (c *Container) Add(child Widget) bool {
	return c.AddAt(child, -1)
}

// AddAt reparents a child at index, with -1 placing it last.
func (c *Container) AddAt(w Widget, index int) bool {
	n := c.binding.owner
	if n == nil || n.managed {
		return false
	}

	if n.list == nil {
		if n.children != ordinaryChildren {
			return false
		}

		n.list = &ChildList{owner: n}
	}

	return n.list.AddAt(w, index)
}

// Remove detaches w if it is an ordinary direct child.
func (c *Container) Remove(w Widget) {
	c.Members().Remove(w)
}

// Move reorders a child without interrupting focus or text editing.
func (c *Container) Move(w Widget, index int) bool {
	return c.Members().Move(w, index)
}
