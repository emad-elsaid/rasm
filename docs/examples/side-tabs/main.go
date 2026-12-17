// SPDX-License-Identifier: GPL-3.0-or-later

// Command side-tabs switches between property pages using side tabs.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidetabs"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region side-tabs
	root := sidetabs.New([]sidetabs.SideTab{
		{
			Icon:  "OBJECT_DATAMODE",
			Title: "Object",
			Page: column.New(
				column.Opt{},
				label.New("Object properties", label.Opt{}),
			),
		},
		{
			Icon:  "MODIFIER",
			Title: "Modifiers",
			Page: column.New(
				column.Opt{},
				label.New("Modifier stack", label.Opt{}),
			),
		},
		{
			Icon:  "MATERIAL",
			Title: "Material",
			Group: true,
			Page: column.New(
				column.Opt{},
				label.New("Material settings", label.Opt{}),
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
			Icon:  "OBJECT_DATAMODE",
			Title: "Object",
			Page: column.New(
				column.Opt{},
				label.New("Object properties", label.Opt{}),
			),
		},
		{
			Icon:  "MODIFIER",
			Title: "Modifiers",
			Page: column.New(
				column.Opt{},
				label.New("Modifier stack", label.Opt{}),
			),
		},
		{
			Icon:  "MATERIAL",
			Title: "Material",
			Group: true,
			Page: column.New(
				column.Opt{},
				label.New("Material settings", label.Opt{}),
			),
		},
	}, sidetabs.Opt{Current: 2})
	// #endregion side-tabs-alternate
	example.Show("side-tabs", 440, 260, root)
}
