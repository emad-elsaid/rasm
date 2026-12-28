// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Container grants an ordinary dynamic owner the ability to reparent and reorder children.
type Container struct{ binding Binding }

// Component supplies the binding for InitBase without making the widget itself a component.
func (c *Container) Component() Component {
	return &c.binding
}

// ChildRevision changes when the container adds, removes or reorders children.
func (c *Container) ChildRevision() uint64 {
	if n := c.binding.owner; n != nil && n.list != nil {
		return n.list.revision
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
	if n == nil || n.children != ordinaryChildren {
		return false
	}

	if n.list == nil {
		n.list = &ChildList{owner: n}
	}

	return n.list.AddAt(w, index)
}

// Remove detaches w if it is an ordinary direct child.
func (c *Container) Remove(w Widget) {
	if n := c.binding.owner; n != nil && n.children == ordinaryChildren {
		n.list.Remove(w)
	}
}

// Move reorders a child without interrupting focus or text editing.
func (c *Container) Move(w Widget, index int) bool {
	n := c.binding.owner

	return n != nil && n.children == ordinaryChildren && n.list.Move(w, index)
}
