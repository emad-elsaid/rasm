// SPDX-License-Identifier: GPL-3.0-or-later

// Command popover-panel opens the same settings from two controls.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
)

func main() {
	// #region popover-panel
	grid := checkbox.New("Show grid", true, checkbox.Opt{})
	owner := popover.New("Display", popover.Opt{}, grid)
	shortcut := button.New("Grid settings", button.Opt{OnClick: func() {
		body := popover.Body(owner)
		panel := popoverpanel.New(&owner.Base, &body.Base)
		owner.Ctx().Popups.Open(panel, owner, nil)
	}})
	// #endregion popover-panel
	example.Show("Popover panel", 440, 180, shortcut, owner)
}
