// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Component is a reusable widget part bound by InitBase.
type Component interface{ AttachTo(owner *Base) }

func collapsed(n *Base) bool {
	c, ok := n.Widget().(interface{ IsCollapsed() bool })

	return ok && c.IsCollapsed()
}

func folded(n *Base) bool {
	if n.parent == nil || !collapsed(n.parent) {
		return false
	}

	owner, ok := n.parent.widget.(interface{ CollapseBody() *Base })

	return !ok || owner.CollapseBody() == n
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
