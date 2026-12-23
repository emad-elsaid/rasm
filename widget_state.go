// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Component is a reusable widget part initialized by its owning constructor.
type Component interface{ attachTo(*Base) }

type component struct{ owner *Base }

// OwnerBase returns the widget base bound by InitBase.
func (c *component) OwnerBase() *Base {
	return c.owner
}

func (c *component) attachTo(n *Base) {
	c.owner = n
}

func collapsed(n *Base) bool {
	c, ok := n.owner().(interface{ IsCollapsed() bool })

	return ok && c.IsCollapsed()
}

func htmlMode(n *Base) bool {
	c, ok := n.owner().(interface{ HTMLMode() bool })

	return ok && c.HTMLMode()
}

func activeEdit(n *Base) *TextEdit {
	if c, ok := n.owner().(interface{ ActiveEdit() *TextEdit }); ok {
		return c.ActiveEdit()
	}

	return nil
}

func nodeEditing(n *Base) *Editing {
	if c, ok := n.owner().(interface{ editingState() *Editing }); ok {
		return c.editingState()
	}

	return nil
}

func clearEdit(n *Base) {
	if editor := nodeEditing(n); editor != nil {
		editor.Edit = nil
	}
}
