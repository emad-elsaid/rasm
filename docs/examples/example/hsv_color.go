// SPDX-License-Identifier: GPL-3.0-or-later

package example

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/widgets/label"
)

// HSVColor keeps a standalone color control and its numeric readout in sync.
type HSVColor struct {
	hsv     [3]float32
	control rasm.Widget
	text    *label.Label
}

// NewHSV takes hue in turns and saturation and brightness in the range 0–1.
func NewHSV(h, s, v float32) *HSVColor {
	return &HSVColor{hsv: [3]float32{h, s, v}}
}

// HSV returns the current hue, saturation and brightness.
func (c *HSVColor) HSV() [3]float32 {
	return c.hsv
}

// SetHSV clamps drags outside the control and updates the displayed values.
func (c *HSVColor) SetHSV(h, s, v float32) {
	c.hsv = [3]float32{h, core.ClampF(s, 0, 1), core.ClampF(v, 0, 1)}
	if c.text != nil {
		c.text.SetText(c.description())
		rasm.Invalidate(c.control)
	}
}

// Readout connects the control to a label showing degrees and percentages.
func (c *HSVColor) Readout(control rasm.Widget) *label.Label {
	c.control = control
	c.text = label.New(c.description(), label.Opt{})

	return c.text
}

func (c *HSVColor) description() string {
	return fmt.Sprintf("H %.0f°   S %.0f%%   V %.0f%%", c.hsv[0]*360, c.hsv[1]*100, c.hsv[2]*100)
}
