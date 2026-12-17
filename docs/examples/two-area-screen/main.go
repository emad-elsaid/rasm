// SPDX-License-Identifier: GPL-3.0-or-later

// Command two-area-screen splits a timeline and properties into two areas.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiscreen "github.com/emad-elsaid/bui-go/ui/screen"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region two-area-screen
	first := uiscreen.Area(
		"Timeline",
		ui.Column(uiwidgets.Label("Frames 1–120", uiwidgets.LabelOpts{})),
		uiscreen.AreaOpts{},
	)
	second := uiscreen.Area(
		"Properties",
		ui.Column(uiwidgets.Label("Transform", uiwidgets.LabelOpts{})),
		uiscreen.AreaOpts{},
	)
	workspace := uiscreen.TwoAreaScreen(
		uiscreen.ScreenOpts{
			Axis:   uiscreen.AxisH,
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
	first := uiscreen.Area(
		"Timeline",
		ui.Column(uiwidgets.Label("Frames 1–120", uiwidgets.LabelOpts{})),
		uiscreen.AreaOpts{},
	)
	second := uiscreen.Area(
		"Properties",
		ui.Column(uiwidgets.Label("Transform", uiwidgets.LabelOpts{})),
		uiscreen.AreaOpts{},
	)
	workspace := uiscreen.TwoAreaScreen(
		uiscreen.ScreenOpts{
			Axis:   uiscreen.AxisV,
			Factor: 0.4,
		},
		first,
		second,
	)
	// #endregion two-area-screen-alternate
	example.Show("Two-area screen alternate", 700, 420, workspace)
}
