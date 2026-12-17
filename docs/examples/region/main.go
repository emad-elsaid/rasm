// SPDX-License-Identifier: GPL-3.0-or-later

// Command region combines a viewport with tool settings in a side region.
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
	// #region region
	sidebar := kit.NewColumn(
		kit.NewLabel("Tool settings", kit.LabelOpts{}),
		kit.NewSeparator(kit.SeparatorOpts{Line: true}),
		kit.NewLabel("Options", kit.LabelOpts{}),
	)
	area := screen.NewAreaWith(
		"Viewport",
		kit.NewColumn(kit.NewLabel(
			"Main window region",
			kit.LabelOpts{},
		)),
		screen.AreaOpts{},
		screen.RegionSpec{
			Node:      sidebar,
			Region:    "sidebar",
			Side:      "right",
			Size:      new(180),
			Resizable: new(true),
		},
	)
	// #endregion region
	example.Show("Region", 680, 360, area)
}

func alternate() {
	// #region region-alternate
	sidebar := kit.NewColumn(
		kit.NewLabel("Tool settings", kit.LabelOpts{}),
		kit.NewSeparator(kit.SeparatorOpts{Line: true}),
		kit.NewLabel("Options", kit.LabelOpts{}),
	)
	area := screen.NewAreaWith(
		"Viewport",
		kit.NewColumn(kit.NewLabel(
			"Main window region",
			kit.LabelOpts{},
		)),
		screen.AreaOpts{},
		screen.RegionSpec{
			Node:      sidebar,
			Region:    "sidebar",
			Side:      "left",
			Size:      new(240),
			Resizable: new(true),
		},
	)
	// #endregion region-alternate
	example.Show("Region alternate", 680, 360, area)
}
