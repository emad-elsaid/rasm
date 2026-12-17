// SPDX-License-Identifier: GPL-3.0-or-later

// Command region combines a viewport with tool settings in a side region.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region region
	sidebar := column.New(
		column.Opt{},
		label.New("Tool settings", label.Opt{}),
		separator.New(separator.Opt{Line: true}),
		label.New("Options", label.Opt{}),
	)
	area := area.New(
		"Viewport",
		column.New(column.Opt{}, label.New(
			"Main window region",
			label.Opt{},
		)),
		area.Opt{},
		screen.ApplyRegion(sidebar, screen.RegionOpts{
			Region:    "sidebar",
			Side:      "right",
			Size:      new(180),
			Resizable: new(true),
		}),
	)
	// #endregion region
	example.Show("Region", 680, 360, area)
}

func alternate() {
	// #region region-alternate
	sidebar := column.New(
		column.Opt{},
		label.New("Tool settings", label.Opt{}),
		separator.New(separator.Opt{Line: true}),
		label.New("Options", label.Opt{}),
	)
	area := area.New(
		"Viewport",
		column.New(column.Opt{}, label.New(
			"Main window region",
			label.Opt{},
		)),
		area.Opt{},
		screen.ApplyRegion(sidebar, screen.RegionOpts{
			Region:    "sidebar",
			Side:      "left",
			Size:      new(240),
			Resizable: new(true),
		}),
	)
	// #endregion region-alternate
	example.Show("Region alternate", 680, 360, area)
}
