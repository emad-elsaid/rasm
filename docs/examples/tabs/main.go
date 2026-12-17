// SPDX-License-Identifier: GPL-3.0-or-later

// Command tabs switches between general and advanced settings.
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
	// #region tabs
	root := panel.NewTabsWith([]panel.Tab{
		{
			Title: "General",
			Page: kit.NewColumn(
				kit.NewLabel("General settings",
					kit.LabelOpts{}),
			),
		},
		{
			Title: "Advanced",
			Page: kit.NewColumn(
				kit.NewLabel("Advanced settings",
					kit.LabelOpts{}),
			),
		},
	}, panel.TabsOpts{Current: 0})
	// #endregion tabs
	example.Show("tabs", 420, 220, root)
}

func alternate() {
	// #region tabs-alternate
	root := panel.NewTabsWith([]panel.Tab{
		{
			Title: "General",
			Page: kit.NewColumn(
				kit.NewLabel("General settings",
					kit.LabelOpts{}),
			),
		},
		{
			Title: "Advanced",
			Page: kit.NewColumn(
				kit.NewLabel("Advanced settings",
					kit.LabelOpts{}),
			),
		},
	}, panel.TabsOpts{Current: 1})
	// #endregion tabs-alternate
	example.Show("tabs", 420, 220, root)
}
