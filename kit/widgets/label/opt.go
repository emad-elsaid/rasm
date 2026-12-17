// SPDX-License-Identifier: GPL-3.0-or-later

package label

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures Label.
type Opt struct {
	kit.Opt
	Icon  string
	Align int
	Color *kit.Color
	Bold  bool
}
