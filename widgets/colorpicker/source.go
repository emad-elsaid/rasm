// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker

import "github.com/emad-elsaid/rasm"

// Source supplies the color and display settings edited by a picker.
type Source interface {
	rasm.Widget
	ColorValue() rasm.Color
	SetValueColor(rasm.Color)
	AlphaEnabled() bool
	SquarePicker() bool
}
