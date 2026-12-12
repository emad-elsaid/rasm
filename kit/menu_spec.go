// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// MenuItem is one entry of BKMenuSpec.
type MenuItem struct {
	Text     string // "-" is a separator
	Icon     int
	Shortcut string
	Checked  int // -1 none, 0/1 checkbox
	Enabled  int
	Ref      any
	Sub      []MenuItem
	Fn       func(data any)
	Data     any
}

// MenuSpecCopy is the deep copy of a menu spec (empty text becomes a separator).
func MenuSpecCopy(items []MenuItem) []MenuItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]MenuItem, len(items))
	for i := range items {
		out[i] = items[i]
		if out[i].Text == "" {
			out[i].Text = "-"
		}
		if len(items[i].Sub) > 0 {
			out[i].Sub = MenuSpecCopy(items[i].Sub)
		}
	}
	return out
}

// SetMenuItems stores a menu button's items through the class's MenuItemOwner hook.
func SetMenuItems(n *Node, items []MenuItem) {
	if n == nil {
		return
	}
	if n.Class.SetMenuItems != nil {
		n.Class.SetMenuItems(n, items)
	}
}

// MenuSpecFreeItem frees one item's submenu.
func MenuSpecFreeItem(it *MenuItem) {
	MenuSpecFree(it.Sub)
}

// MenuSpecFree frees every item's submenu.
func MenuSpecFree(items []MenuItem) {
	for i := range items {
		MenuSpecFreeItem(&items[i])
	}
}
