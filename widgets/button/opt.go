// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures Button.
type Opt struct {
	rasm.Opt
	Icon    string
	Flat    bool // no emboss
	OnClick func()
}
