// SPDX-License-Identifier: GPL-3.0-or-later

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
	// #region region
	sidebar := ui.Column(
		uiwidgets.Label("Tool settings", uiwidgets.LabelOpts{}),
		uiwidgets.Separator(uiwidgets.SeparatorOpts{Line: true}),
		uiwidgets.Label("Options", uiwidgets.LabelOpts{}),
	)
	area := uiscreen.Area(
		"Viewport",
		ui.Column(uiwidgets.Label(
			"Main window region",
			uiwidgets.LabelOpts{},
		)),
		uiscreen.AreaOpts{},
		uiscreen.RegionSpec{
			Node: sidebar,
			RegionOpts: uiscreen.RegionOpts{
				Region:    "sidebar",
				Side:      "right",
				Size:      new(180),
				Resizable: new(true),
			},
		},
	)
	// #endregion region
	example.Show("Region", 680, 360, area)
}

func alternate() {
	// #region region-alternate
	sidebar := ui.Column(
		uiwidgets.Label("Tool settings", uiwidgets.LabelOpts{}),
		uiwidgets.Separator(uiwidgets.SeparatorOpts{Line: true}),
		uiwidgets.Label("Options", uiwidgets.LabelOpts{}),
	)
	area := uiscreen.Area(
		"Viewport",
		ui.Column(uiwidgets.Label(
			"Main window region",
			uiwidgets.LabelOpts{},
		)),
		uiscreen.AreaOpts{},
		uiscreen.RegionSpec{
			Node: sidebar,
			RegionOpts: uiscreen.RegionOpts{
				Region:    "sidebar",
				Side:      "left",
				Size:      new(240),
				Resizable: new(true),
			},
		},
	)
	// #endregion region-alternate
	example.Show("Region alternate", 680, 360, area)
}
