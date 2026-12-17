// SPDX-License-Identifier: GPL-3.0-or-later

package sidetabs

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures a sidetabs widget.
type Opt struct {
	kit.Opt
	Current  int
	OnChange func(index int)
}
