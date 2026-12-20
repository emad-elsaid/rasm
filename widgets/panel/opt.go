// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures a panel widget.
type Opt struct {
	rasm.Opt
	Icon      *icons.Icon
	Collapsed bool
	Category  string        // in a Sidebar: the tab it shows under
	Pinned    bool          // in a Sidebar: shown under every tab
	Header    []rasm.Widget // header widgets, before the title's body
	OnToggle  func(bool)    // opened or closed
	OnPin     func(bool)    // the pin toggled
	OnMove    func(from, to int)
}
