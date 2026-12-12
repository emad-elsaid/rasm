// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import "github.com/emad-elsaid/bui-go/kit"

// DropdownClass returns the Dropdown class.
func DropdownClass() *kit.Class { return pickerDropdownClass }

// NewDropdown creates a Dropdown node.
func NewDropdown() *kit.Node { return kit.NewNode(pickerDropdownClass) }

// EnumClass returns the Enum class.
func EnumClass() *kit.Class { return pickerEnumClass }

// NewEnum creates a Enum node.
func NewEnum() *kit.Node { return kit.NewNode(pickerEnumClass) }

// PopoverClass returns the Popover class.
func PopoverClass() *kit.Class { return pickerPopoverClass }

// NewPopover creates a Popover node.
func NewPopover() *kit.Node { return kit.NewNode(pickerPopoverClass) }

// MenubuttonClass returns the Menubutton class.
func MenubuttonClass() *kit.Class { return pickerMenubuttonClass }

// NewMenubutton creates a Menubutton node.
func NewMenubutton() *kit.Node { return kit.NewNode(pickerMenubuttonClass) }

// MenubarClass returns the Menubar class.
func MenubarClass() *kit.Class { return pickerMenubarClass }

// NewMenubar creates a Menubar node.
func NewMenubar() *kit.Node { return kit.NewNode(pickerMenubarClass) }

// MenuClass returns the Menu class.
func MenuClass() *kit.Class { return menuClass }

// PieClass returns the Pie class.
func PieClass() *kit.Class { return pieClass }
