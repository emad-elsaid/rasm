// SPDX-License-Identifier: GPL-3.0-or-later

package controls

import "github.com/emad-elsaid/bui-go/kit"

// ButtonClass returns the Button class.
func ButtonClass() *kit.Class { return buttonClass }

// NewButton creates a Button node.
func NewButton() *kit.Node { return kit.NewNode(buttonClass) }

// CheckboxClass returns the Checkbox class.
func CheckboxClass() *kit.Class { return checkboxClass }

// NewCheckbox creates a Checkbox node.
func NewCheckbox() *kit.Node { return kit.NewNode(checkboxClass) }

// ToggleClass returns the Toggle class.
func ToggleClass() *kit.Class { return toggleClass }

// NewToggle creates a Toggle node.
func NewToggle() *kit.Node { return kit.NewNode(toggleClass) }

// DecoratorClass returns the Decorator class.
func DecoratorClass() *kit.Class { return decoratorClass }

// NewDecorator creates a Decorator node.
func NewDecorator() *kit.Node { return kit.NewNode(decoratorClass) }

// RadioClass returns the Radio class.
func RadioClass() *kit.Class { return radioClass }

// NewRadio creates a Radio node.
func NewRadio() *kit.Node { return kit.NewNode(radioClass) }
