// SPDX-License-Identifier: GPL-3.0-or-later

package disclosure

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures the initial visibility and user toggle callback.
type Opt struct {
	kit.Opt
	Collapsed bool
	OnToggle  func(open bool)
}
