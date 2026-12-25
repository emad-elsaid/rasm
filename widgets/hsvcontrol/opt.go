// SPDX-License-Identifier: GPL-3.0-or-later

package hsvcontrol

import "github.com/emad-elsaid/rasm"

// Mode selects which HSV channels the pointer controls.
type Mode uint8

// Circle and Square select two channels; each strip selects one.
const (
	Circle     Mode = iota // Hue by angle, saturation by radius.
	Square                 // Saturation across, value upward.
	HueStrip               // Hue across.
	ValueStrip             // Value upward.
)

// Opt configures an HSV control, defaulting to Circle.
type Opt struct {
	rasm.Opt
	Mode Mode
}
