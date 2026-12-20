// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker

func (p *ColorPicker) TestSource() Source {
	return p.swatch
}

func (p *ColorPicker) TestSetRGB(rgb [3]float32) {
	p.setRGB(rgb)
}
