// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ChangeHook runs composite wiring before dispatching a value change.
type ChangeHook struct{ OnChange func() }

func (c *ChangeHook) beforeChange() {
	if c.OnChange != nil {
		c.OnChange()
	}
}
