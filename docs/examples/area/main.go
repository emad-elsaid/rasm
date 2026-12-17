// SPDX-License-Identifier: GPL-3.0-or-later

// Command area builds an editor area with a header and content column.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	uiscreen "github.com/emad-elsaid/bui-go/ui/screen"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region area
	body := ui.Column(uiwidgets.Label("Editor contents", uiwidgets.LabelOpts{}))
	area := uiscreen.Area(
		"Image Editor",
		body,
		uiscreen.AreaOpts{
			Header: []*kit.Node{
				uiwidgets.Label("View", uiwidgets.LabelOpts{}),
				uiwidgets.Separator(uiwidgets.SeparatorOpts{}),
				uiwidgets.Label("Image", uiwidgets.LabelOpts{}),
			},
		},
	)
	// #endregion area
	example.Show("Area", 620, 300, area)
}

func alternate() {
	// #region area-alternate
	body := ui.Column(
		uiwidgets.Label("Scene contents", uiwidgets.LabelOpts{}),
	)
	area := uiscreen.Area(
		"Scene Editor",
		body,
		uiscreen.AreaOpts{
			Header: []*kit.Node{
				uiwidgets.Label("Scene", uiwidgets.LabelOpts{}),
				uiwidgets.Separator(uiwidgets.SeparatorOpts{}),
				uiwidgets.Label("Objects", uiwidgets.LabelOpts{}),
			},
		},
	)
	// #endregion area-alternate
	example.Show("Area alternate", 620, 300, area)
}
