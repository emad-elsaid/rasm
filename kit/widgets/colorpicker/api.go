// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker

import "github.com/emad-elsaid/bui-go/kit"

// NewSwatch creates an opaque white color well with alpha editing enabled.
func NewSwatch() *Swatch {
	w := &Swatch{Alpha: true}
	kit.InitBase(w, &w.LabelText, &w.ColorField)
	w.Color = [4]float32{1, 1, 1, 1}

	return w
}
