// SPDX-License-Identifier: GPL-3.0-or-later

package label

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures Label.
type Opt struct {
	rasm.Opt
	Icon  string
	Align int
	Color *rasm.Color
	Muted bool // Reduce theme text opacity for supporting labels; explicit Color takes precedence.
	Bold  bool
}
