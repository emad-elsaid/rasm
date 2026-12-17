// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import "github.com/emad-elsaid/bui-go/kit"

// NewDropdown creates a combo box with zero-based integer choices.
func NewDropdown() *Dropdown {
	w := &Dropdown{}
	kit.InitBase(w)
	choiceInit(w.BaseWidget())

	return w
}

// NewEnum creates a segmented selector with zero-based choices.
func NewEnum() *Enum {
	w := &Enum{}
	kit.InitBase(w)
	choiceInit(w.BaseWidget())

	return w
}

// NewPopover creates a popup button with an empty body column.
func NewPopover() *Popover {
	w := &Popover{}
	kit.InitBase(w)
	popoverInit(w.BaseWidget())

	return w
}

// NewMenubutton creates a pulldown button without menu items.
func NewMenubutton() *Menubutton {
	w := &Menubutton{}
	kit.InitBase(w)

	return w
}

// NewMenubar creates a horizontal container for pulldown buttons.
func NewMenubar() *Menubar {
	w := &Menubar{}
	kit.InitBase(w)

	return w
}
