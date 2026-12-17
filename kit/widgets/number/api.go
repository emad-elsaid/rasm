// SPDX-License-Identifier: GPL-3.0-or-later

package number

import "github.com/emad-elsaid/bui-go/kit"

// NewNumber creates a Number node.
func NewNumber() *Number {
	w := &Number{}
	kit.InitBase(w, &w.LabelText, &w.HoverIndex, &w.NumericRange)
	w.Vmin = -1e30
	w.Vmax = 1e30

	return w
}

// NewSlider creates a Slider node.
func NewSlider() *Slider {
	w := &Slider{}
	kit.InitBase(w, &w.LabelText, &w.HoverIndex, &w.NumericRange)
	w.Vmin = 0
	w.Vmax = 1
	w.HasMin, w.HasMax = true, true

	return w
}
