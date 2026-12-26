// SPDX-License-Identifier: GPL-3.0-or-later

// Command side-tabs switches between property pages using side tabs.
package main

import (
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
	root := sidetabs.New([]sidetabs.SideTab{
		{
			Icon:  icons.ObjectDatamode(),
			Title: "Object",
			Page: column.New(
				column.Opt{},
				text.New("Object properties", text.Opt{}),
			),
		},
		{
			Icon:  icons.Modifier(),
			Title: "Modifiers",
			Page: column.New(
				column.Opt{},
				text.New("Modifier stack", text.Opt{}),
			),
		},
		{
			Icon:  icons.Material(),
			Title: "Material",
			Group: true,
			Page: column.New(
				column.Opt{},
				text.New("Material settings", text.Opt{}),
			),
		},
	}, sidetabs.Opt{})
	// #endregion side-tabs
	example.Show("side-tabs", 440, 260, root)
}

func alternate() {
	// #region side-tabs-alternate
	root := sidetabs.New([]sidetabs.SideTab{
		{
			Icon:  icons.ObjectDatamode(),
			Title: "Object",
			Page: column.New(
				column.Opt{},
				text.New("Object properties", text.Opt{}),
			),
		},
		{
			Icon:  icons.Modifier(),
			Title: "Modifiers",
			Page: column.New(
				column.Opt{},
				text.New("Modifier stack", text.Opt{}),
			),
		},
		{
			Icon:  icons.Material(),
			Title: "Material",
			Group: true,
			Page: column.New(
				column.Opt{},
				text.New("Material settings", text.Opt{}),
			),
		},
	}, sidetabs.Opt{Current: 2})
	// #endregion side-tabs-alternate
	example.Show("side-tabs", 440, 260, root)
}
