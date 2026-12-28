// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Component is a reusable widget part initialized by its owning constructor.
type Component interface{ AttachTo(owner *Base) }

func collapsed(n *Base) bool {
	c, ok := n.Widget().(interface{ IsCollapsed() bool })

	return ok && c.IsCollapsed()
}

func htmlMode(n *Base) bool {
	c, ok := n.Widget().(interface{ HTMLMode() bool })

	return ok && c.HTMLMode()
}

func clearEdit(n *Base) {
	if editor, ok := n.Widget().(interface{ ClearEdit() }); ok {
		editor.ClearEdit()
	}
}
