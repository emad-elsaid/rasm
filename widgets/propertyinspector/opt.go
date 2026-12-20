// SPDX-License-Identifier: GPL-3.0-or-later

package propertyinspector

import "github.com/emad-elsaid/rasm"

// Opt reports the edited field index after values, keyframes or links change.
type Opt struct {
	rasm.Opt
	OnChange func(index int)
}
