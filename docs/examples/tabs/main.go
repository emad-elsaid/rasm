// SPDX-License-Identifier: GPL-3.0-or-later

// Command tabs switches between general and advanced settings.
package main

import (
	"github.com/emad-elsaid/rasm"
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
	root := rasm.Init(&tabs.Tabs{
		Tabs: []tabs.Tab{
			{
				Title: "General",
				Page: rasm.Init(
					&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "General settings"})}},
				),
			},
			{
				Title: "Advanced",
				Page: rasm.Init(
					&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Advanced settings"})}},
				),
			},
		},
	})
	// #endregion tabs
	example.Show("tabs", 420, 220, root)
}

func alternate() {
	// #region tabs-alternate
	root := rasm.Init(&tabs.Tabs{
		Tabs: []tabs.Tab{
			{
				Title: "General",
				Page: rasm.Init(
					&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "General settings"})}},
				),
			},
			{
				Title: "Advanced",
				Page: rasm.Init(
					&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Advanced settings"})}},
				),
			},
		},
		Current: 1,
	})
	// #endregion tabs-alternate
	example.Show("tabs", 420, 220, root)
}
