// SPDX-License-Identifier: GPL-3.0-or-later

// Command area builds an editor area with a header and content column.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region area
	body := kit.NewColumn(kit.NewLabel("Editor contents", kit.LabelOpts{}))
	area := screen.NewAreaWith(
		"Image Editor",
		body,
		screen.AreaOpts{
			Header: []kit.Widget{
				kit.NewLabel("View", kit.LabelOpts{}),
				kit.NewSeparator(kit.SeparatorOpts{}),
				kit.NewLabel("Image", kit.LabelOpts{}),
			},
		},
	)
	// #endregion area
	example.Show("Area", 620, 300, area)
}

func alternate() {
	// #region area-alternate
	body := kit.NewColumn(
		kit.NewLabel("Scene contents", kit.LabelOpts{}),
	)
	area := screen.NewAreaWith(
		"Scene Editor",
		body,
		screen.AreaOpts{
			Header: []kit.Widget{
				kit.NewLabel("Scene", kit.LabelOpts{}),
				kit.NewSeparator(kit.SeparatorOpts{}),
				kit.NewLabel("Objects", kit.LabelOpts{}),
			},
		},
	)
	// #endregion area-alternate
	example.Show("Area alternate", 620, 300, area)
}
