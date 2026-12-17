// SPDX-License-Identifier: GPL-3.0-or-later

// Command two-area-screen splits a timeline and properties into two areas.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region two-area-screen
	first := screen.NewAreaWith(
		"Timeline",
		kit.NewColumn(kit.NewLabel("Frames 1–120", kit.LabelOpts{})),
		screen.AreaOpts{},
	)
	second := screen.NewAreaWith(
		"Properties",
		kit.NewColumn(kit.NewLabel("Transform", kit.LabelOpts{})),
		screen.AreaOpts{},
	)
	workspace := screen.NewTwoAreaScreen(
		screen.ScreenOpts{
			Axis:   screen.AxisH,
			Factor: 0.7,
		},
		first,
		second,
	)
	// #endregion two-area-screen
	example.Show("Two-area screen", 700, 420, workspace)
}

func alternate() {
	// #region two-area-screen-alternate
	first := screen.NewAreaWith(
		"Timeline",
		kit.NewColumn(kit.NewLabel("Frames 1–120", kit.LabelOpts{})),
		screen.AreaOpts{},
	)
	second := screen.NewAreaWith(
		"Properties",
		kit.NewColumn(kit.NewLabel("Transform", kit.LabelOpts{})),
		screen.AreaOpts{},
	)
	workspace := screen.NewTwoAreaScreen(
		screen.ScreenOpts{
			Axis:   screen.AxisV,
			Factor: 0.4,
		},
		first,
		second,
	)
	// #endregion two-area-screen-alternate
	example.Show("Two-area screen alternate", 700, 420, workspace)
}
