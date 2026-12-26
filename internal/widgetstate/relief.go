// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate

import (
	"github.com/emad-elsaid/rasm"
)

// Embossed reports whether the button draws a raised background.
func (v *Relief) Embossed() bool {
	return v.Emboss
}

// Relief controls the raised background on buttons and toggles.
type Relief struct {
	rasm.Binding
	Emboss bool
}

// SetEmboss toggles the raised or recessed control background.
func (v *Relief) SetEmboss(on bool) {
	n := v.OwnerBase()
	n.UpdateStyle(&v.Emboss, on, false)
}

// AttachTo initializes the component when its owner is constructed.
func (v *Relief) AttachTo(n *rasm.Base) {
	v.Binding.AttachTo(n)

	v.Emboss = true
}
