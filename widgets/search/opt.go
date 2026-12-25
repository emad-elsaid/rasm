// SPDX-License-Identifier: GPL-3.0-or-later

package search

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures a live search field.
type Opt struct {
	rasm.Opt
	Tooltip     rasm.Widget
	Placeholder string
	Icon        icons.Icon
	OnChange    func(string)
}
