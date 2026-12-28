// SPDX-License-Identifier: GPL-3.0-or-later

// Command popover-panel opens the same settings from two controls.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region popover-panel
	grid := rasm.Init(&checkbox.Checkbox{Label: text.Text{Text: "Show grid"}, Value: 1})
	owner := rasm.Init(&popover.Popover{Caption: text.Text{Text: "Display"}, Content: []rasm.Widget{grid}})
	shortcut := rasm.Init(&button.Button{
		Caption: text.Text{Text: "Grid settings"},
		OnClick: func() {
			body := popover.Body(owner)
			panel := rasm.Init(&popoverpanel.PopoverPanel{Owner: &owner.Base, Body: &body.Base})
			owner.Ctx().Popups.Open(panel, owner, nil)
		},
	})
	// #endregion popover-panel
	example.Show("Popover panel", 440, 180, shortcut, owner)
}
