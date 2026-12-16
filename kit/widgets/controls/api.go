// SPDX-License-Identifier: GPL-3.0-or-later

package controls

import "github.com/emad-elsaid/bui-go/kit"

// NewButton creates a Button node.
func NewButton() *Button {
	w := &Button{}
	kit.InitBase(w)

	return w
}

// NewCheckbox creates a Checkbox node.
func NewCheckbox() *Checkbox {
	w := &Checkbox{}
	kit.InitBase(w)

	return w
}

// NewToggle creates a Toggle node.
func NewToggle() *Toggle {
	w := &Toggle{}
	kit.InitBase(w)

	return w
}

// NewDecorator creates a Decorator node.
func NewDecorator() *Decorator {
	w := &Decorator{}
	kit.InitBase(w)

	return w
}

// NewRadio creates a Radio node.
func NewRadio() *Radio {
	w := &Radio{}
	kit.InitBase(w)

	return w
}
