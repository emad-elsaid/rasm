// SPDX-License-Identifier: GPL-3.0-or-later

// Command side-tabs switches between property pages using side tabs.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region side-tabs
	root := rasm.Init(&sidetabs.Sidetabs{
		Tabs: []sidetabs.SideTab{
			{
				Icon:  icons.ObjectDatamode(),
				Title: "Object",
				Page:  &column.Column{Content: []rasm.Widget{&text.Text{String: "Object properties"}}},
			},
			{
				Icon:  icons.Modifier(),
				Title: "Modifiers",
				Page:  &column.Column{Content: []rasm.Widget{&text.Text{String: "Modifier stack"}}},
			},
			{
				Icon:  icons.Material(),
				Title: "Material",
				Group: true,
				Page:  &column.Column{Content: []rasm.Widget{&text.Text{String: "Material settings"}}},
			},
		},
	})
	// #endregion side-tabs
	example.Show("side-tabs", 440, 260, root)
}

func alternate() {
	// #region side-tabs-alternate
	root := rasm.Init(&sidetabs.Sidetabs{
		Tabs: []sidetabs.SideTab{
			{
				Icon:  icons.ObjectDatamode(),
				Title: "Object",
				Page:  &column.Column{Content: []rasm.Widget{&text.Text{String: "Object properties"}}},
			},
			{
				Icon:  icons.Modifier(),
				Title: "Modifiers",
				Page:  &column.Column{Content: []rasm.Widget{&text.Text{String: "Modifier stack"}}},
			},
			{
				Icon:  icons.Material(),
				Title: "Material",
				Group: true,
				Page:  &column.Column{Content: []rasm.Widget{&text.Text{String: "Material settings"}}},
			},
		},
		Current: 2,
	})
	// #endregion side-tabs-alternate
	example.Show("side-tabs", 440, 260, root)
}
