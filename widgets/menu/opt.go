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
	History *RecentSearches // nil keeps search choices private to this menu
}

// ChoiceOpts configures Dropdown and Enum.
type ChoiceOpts struct {
	rasm.Opt
	Icons    []icons.Icon // parallel to the items; zero leaves an item iconless
	OnChange func(value string)
}

// Opts configures Show.
type Opts struct {
	History *RecentSearches // reuse across calls to rank recent choices first
	Title   string
	At      *[2]int           // nil: below the owner
	OnPick  func(text string) // items without OnClick, Ref or Data
}
