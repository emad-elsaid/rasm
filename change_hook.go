// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ChangeHook runs composite wiring before dispatching a value change.
type ChangeHook struct {
	BeforeChange func()
	changingText *string
}

// ChangingText reports whether Changed is dispatching this text, including during BeforeChange.
func (c *ChangeHook) ChangingText(value string) bool {
	return c.changingText != nil && *c.changingText == value
}

func (c *ChangeHook) changeHook() *ChangeHook {
	return c
}
