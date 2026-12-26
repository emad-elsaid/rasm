// SPDX-License-Identifier: GPL-3.0-or-later

// Command tabs switches between general and advanced settings.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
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
				text.New("General settings", text.Opt{}),
			),
		},
		{
			Title: "Advanced",
			Page: column.New(
				column.Opt{},
				text.New("Advanced settings", text.Opt{}),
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
				text.New("General settings", text.Opt{}),
			),
		},
		{
			Title: "Advanced",
			Page: column.New(
				column.Opt{},
				text.New("Advanced settings", text.Opt{}),
			),
		},
	}, tabs.Opt{Current: 1})
	// #endregion tabs-alternate
	example.Show("tabs", 420, 220, root)
}
