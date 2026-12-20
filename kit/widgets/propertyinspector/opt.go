// SPDX-License-Identifier: GPL-3.0-or-later

package propertyinspector

import "github.com/emad-elsaid/bui-go/kit"

// Opt reports the edited field index after values, keyframes or links change.
type Opt struct {
	kit.Opt
	OnChange func(index int)
}
