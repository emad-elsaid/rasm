// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Init initializes a widget at its final address and returns the same pointer for use in expressions.
func Init[T Widget](w T) T {
	w.Init()

	return w
}
