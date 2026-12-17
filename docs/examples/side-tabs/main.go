// SPDX-License-Identifier: GPL-3.0-or-later

// Command side-tabs switches between property pages using side tabs.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region side-tabs
	root := ui.SideTabs([]ui.SideTab{
		{
			Icon:  "OBJECT_DATAMODE",
			Title: "Object",
			Page: ui.Column(
				uiwidgets.Label("Object properties",
					uiwidgets.LabelOpts{}),
			),
		},
		{
			Icon:  "MODIFIER",
			Title: "Modifiers",
			Page: ui.Column(
				uiwidgets.Label("Modifier stack",
					uiwidgets.LabelOpts{}),
			),
		},
		{
			Icon:  "MATERIAL",
			Title: "Material",
			Group: true,
			Page: ui.Column(
				uiwidgets.Label("Material settings",
					uiwidgets.LabelOpts{}),
			),
		},
	})
	// #endregion side-tabs
	example.Show("side-tabs", 440, 260, root)
}

func alternate() {
	// #region side-tabs-alternate
	root := ui.SideTabs([]ui.SideTab{
		{
			Icon:  "OBJECT_DATAMODE",
			Title: "Object",
			Page: ui.Column(
				uiwidgets.Label("Object properties",
					uiwidgets.LabelOpts{}),
			),
		},
		{
			Icon:  "MODIFIER",
			Title: "Modifiers",
			Page: ui.Column(
				uiwidgets.Label("Modifier stack",
					uiwidgets.LabelOpts{}),
			),
		},
		{
			Icon:  "MATERIAL",
			Title: "Material",
			Group: true,
			Page: ui.Column(
				uiwidgets.Label("Material settings",
					uiwidgets.LabelOpts{}),
			),
		},
	}, ui.TabsOpts{Current: 2})
	// #endregion side-tabs-alternate
	example.Show("side-tabs", 440, 260, root)
}
