// SPDX-License-Identifier: GPL-3.0-or-later

package disclosure

import "github.com/emad-elsaid/rasm"

// Opt configures the initial visibility and user toggle callback.
type Opt struct {
	rasm.Opt
	Collapsed bool
	OnToggle  func(open bool)
}
