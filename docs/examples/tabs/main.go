// SPDX-License-Identifier: GPL-3.0-or-later

// Command tabs switches between general and advanced settings.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/tabs"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region tabs
	root := tabs.New([]tabs.Tab{
		{
			Title: "General",
			Page: column.New(
				column.Opt{},
				label.New("General settings", label.Opt{}),
			),
		},
		{
			Title: "Advanced",
			Page: column.New(
				column.Opt{},
				label.New("Advanced settings", label.Opt{}),
			),
		},
	}, tabs.Opt{Current: 0})
	// #endregion tabs
	example.Show("tabs", 420, 220, root)
}

func alternate() {
	// #region tabs-alternate
	root := tabs.New([]tabs.Tab{
		{
			Title: "General",
			Page: column.New(
				column.Opt{},
				label.New("General settings", label.Opt{}),
			),
		},
		{
			Title: "Advanced",
			Page: column.New(
				column.Opt{},
				label.New("Advanced settings", label.Opt{}),
			),
		},
	}, tabs.Opt{Current: 1})
	// #endregion tabs-alternate
	example.Show("tabs", 420, 220, root)
}
