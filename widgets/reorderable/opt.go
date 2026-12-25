// SPDX-License-Identifier: GPL-3.0-or-later

package reorderable

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures the stack and reports committed moves in zero-based child indices.
type Opt struct {
	rasm.Opt
	Tooltip string
	Align   bool
	Spacing *int
	Padding int
	OnMove  func(from, to int)
}
