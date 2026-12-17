// SPDX-License-Identifier: GPL-3.0-or-later

package badge

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt is Badge's option set.
type Opt struct {
	kit.Opt
	Color     *kit.Color // nil keeps the theme accent
	TextColor *kit.Color // nil keeps the theme text color
}
