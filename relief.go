// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Embossed reports whether the button draws a raised background.
func (v *Relief) Embossed() bool {
	return v.Emboss
}

// Relief controls the raised background on buttons and toggles.
type Relief struct {
	component
	Emboss bool
}

// SetEmboss toggles the raised or recessed control background.
func (v *Relief) SetEmboss(on bool) {
	n := v.owner
	n.UpdateStyle(&v.Emboss, on, false)
}

func (v *Relief) attachTo(n *Base) {
	v.owner = n
	v.Emboss = true
}
