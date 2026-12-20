// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures a menu's heading and initially highlighted item.
type Opt struct {
	Title   string
	Current string
}

// ChoiceOpts configures Dropdown and Enum.
type ChoiceOpts struct {
	rasm.Opt
	Icons    []*icons.Icon // parallel to the items; nil leaves an item iconless
	OnChange func(value string)
}

// MenuOpts configures MenuShow.
type MenuOpts struct {
	Title  string
	At     *[2]int           // nil: below the owner
	OnPick func(text string) // items without OnClick, Ref or Data
}
