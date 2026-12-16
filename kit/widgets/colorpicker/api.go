// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker

import "github.com/emad-elsaid/bui-go/kit"

func NewSwatch() *Swatch {
	w := &Swatch{}
	n := kit.InitBase(w)
	n.Color = [4]float32{1, 1, 1, 1}
	n.Flags |= kit.NFAlpha
	return w
}
