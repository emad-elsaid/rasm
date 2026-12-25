// SPDX-License-Identifier: GPL-3.0-or-later

package hotkey

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures a shortcut capture field.
type Opt struct {
	rasm.Opt
	Tooltip     rasm.Widget
	Placeholder string
	OnChange    func(string)
}
