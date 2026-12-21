// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ResetValue invokes the widget's reset action if it has one.
func ResetValue(w Widget) {
	n := BaseOf(w)
	if n == nil {
		return
	}

	if resetter, ok := n.Widget.(Resetter); ok {
		resetter.Reset()
	}
}
