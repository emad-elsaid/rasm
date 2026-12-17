// SPDX-License-Identifier: GPL-3.0-or-later

// Command side-tabs switches between property pages using side tabs.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region side-tabs
	root := panel.NewSideTabs([]panel.SideTab{
		{
			Icon:  "OBJECT_DATAMODE",
			Title: "Object",
			Page: kit.NewColumn(
				kit.NewLabel("Object properties",
					kit.LabelOpts{}),
			),
		},
		{
			Icon:  "MODIFIER",
			Title: "Modifiers",
			Page: kit.NewColumn(
				kit.NewLabel("Modifier stack",
					kit.LabelOpts{}),
			),
		},
		{
			Icon:  "MATERIAL",
			Title: "Material",
			Group: true,
			Page: kit.NewColumn(
				kit.NewLabel("Material settings",
					kit.LabelOpts{}),
			),
		},
	})
	// #endregion side-tabs
	example.Show("side-tabs", 440, 260, root)
}

func alternate() {
	// #region side-tabs-alternate
	root := panel.NewSideTabs([]panel.SideTab{
		{
			Icon:  "OBJECT_DATAMODE",
			Title: "Object",
			Page: kit.NewColumn(
				kit.NewLabel("Object properties",
					kit.LabelOpts{}),
			),
		},
		{
			Icon:  "MODIFIER",
			Title: "Modifiers",
			Page: kit.NewColumn(
				kit.NewLabel("Modifier stack",
					kit.LabelOpts{}),
			),
		},
		{
			Icon:  "MATERIAL",
			Title: "Material",
			Group: true,
			Page: kit.NewColumn(
				kit.NewLabel("Material settings",
					kit.LabelOpts{}),
			),
		},
	}, panel.TabsOpts{Current: 2})
	// #endregion side-tabs-alternate
	example.Show("side-tabs", 440, 260, root)
}
