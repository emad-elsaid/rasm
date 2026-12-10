// Picker widget plugin: registers dropdown, enum, swatch, popover,
// menubutton and menubar with the kit registry at init.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package picker

import "github.com/emad-elsaid/bui-go/kit"

func init() {
	newPickerClasses()
	kit.RegisterClass(pickerDropdownClass)
	kit.RegisterClass(pickerEnumClass)
	kit.RegisterClass(pickerSwatchClass)
	kit.RegisterClass(pickerPopoverClass)
	kit.RegisterClass(pickerMenubuttonClass)
	kit.RegisterClass(pickerMenubarClass)
}
