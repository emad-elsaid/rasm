// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures Button.
type Opt struct {
	rasm.Opt
	Icon    *icons.Icon
	Flat    bool // no emboss
	OnClick func()
}
