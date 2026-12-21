// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "github.com/emad-elsaid/rasm/icons"

// MenuItem represents a menu command, separator or submenu.
type MenuItem struct {
	Text     string // "-" is a separator
	Icon     *icons.Icon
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
