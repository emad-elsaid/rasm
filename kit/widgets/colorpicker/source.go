// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker

import "github.com/emad-elsaid/bui-go/kit"

// Source supplies the color and display settings edited by a picker.
type Source interface {
	kit.Widget
	ColorValue() kit.Color
	SetValueColor(kit.Color)
	AlphaEnabled() bool
	SquarePicker() bool
}
