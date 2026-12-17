// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import "github.com/emad-elsaid/bui-go/kit"

func NewDropdown() *Dropdown {
	w := &Dropdown{}
	kit.InitBase(w)
	choiceInit(w.BaseWidget())
	return w
}

func NewEnum() *Enum {
	w := &Enum{}
	kit.InitBase(w)
	choiceInit(w.BaseWidget())
	return w
}

func NewPopover() *Popover {
	w := &Popover{}
	kit.InitBase(w)
	popoverInit(w.BaseWidget())
	return w
}

func NewMenubutton() *Menubutton {
	w := &Menubutton{}
	kit.InitBase(w)

	return w
}

func NewMenubar() *Menubar {
	w := &Menubar{}
	kit.InitBase(w)

	return w
}
