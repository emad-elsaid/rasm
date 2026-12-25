// SPDX-License-Identifier: GPL-3.0-or-later

package progress

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures Progress.
type Opt struct {
	rasm.Opt
	Tooltip rasm.Widget
	Text    string
}
