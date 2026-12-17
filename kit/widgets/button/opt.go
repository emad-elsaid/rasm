// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures Button.
type Opt struct {
	kit.Opt
	Icon    string
	Flat    bool // no emboss
	OnClick func()
}
