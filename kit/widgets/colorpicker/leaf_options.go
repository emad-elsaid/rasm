// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker

import "github.com/emad-elsaid/bui-go/kit"

// SwatchOpts configures ColorSwatch.
type SwatchOpts struct {
	kit.Opts
	Picker   string // "circle" (default) or "square"
	NoAlpha  bool
	OnChange func(value kit.Color)
}

// NewColorSwatch creates an RGBA color field; a click opens the color picker.
func NewColorSwatch(label string, value kit.Color, options ...SwatchOpts) *Swatch {
	o := kit.OneOption(options)
	n := NewSwatch()
	o.Apply(n)
	if label != "" {
		n.SetLabel(label)
	}
	if o.Picker == "square" {
		n.SetSquare(true)
	}
	if o.NoAlpha {
		n.SetAlpha(false)
	}
	n.SetColor([4]float32(value))
	if o.OnChange != nil {
		cb := o.OnChange
		kit.On(n, kit.Handlers{Change: func(kit.Widget) {
			cb(n.ColorValue())
		}})
	}

	return n
}
