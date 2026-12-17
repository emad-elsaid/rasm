// SPDX-License-Identifier: GPL-3.0-or-later

// Command tabs switches between general and advanced settings.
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
	// #region tabs
	root := ui.Tabs([]ui.Tab{
		{
			Title: "General",
			Page: ui.Column(
				uiwidgets.Label("General settings",
					uiwidgets.LabelOpts{}),
			),
		},
		{
			Title: "Advanced",
			Page: ui.Column(
				uiwidgets.Label("Advanced settings",
					uiwidgets.LabelOpts{}),
			),
		},
	}, ui.TabsOpts{Current: 0})
	// #endregion tabs
	example.Show("tabs", 420, 220, root)
}

func alternate() {
	// #region tabs-alternate
	root := ui.Tabs([]ui.Tab{
		{
			Title: "General",
			Page: ui.Column(
				uiwidgets.Label("General settings",
					uiwidgets.LabelOpts{}),
			),
		},
		{
			Title: "Advanced",
			Page: ui.Column(
				uiwidgets.Label("Advanced settings",
					uiwidgets.LabelOpts{}),
			),
		},
	}, ui.TabsOpts{Current: 1})
	// #endregion tabs-alternate
	example.Show("tabs", 420, 220, root)
}
