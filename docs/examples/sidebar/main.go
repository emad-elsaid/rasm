// SPDX-License-Identifier: GPL-3.0-or-later

// Command sidebar groups transform and display panels in a sidebar.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region sidebar
	root := rasm.Init(&sidebar.Sidebar{
		Content: []rasm.Widget{
			rasm.Init(&panel.Panel{
				Title:    text.Text{String: "Transform"},
				Category: "Item",
				Content: []rasm.Widget{
					rasm.Init(&text.Text{String: "Location: 0, 0, 0"}),
				},
			}),
			rasm.Init(&panel.Panel{
				Title:    text.Text{String: "Display"},
				Category: "View",
				Content:  []rasm.Widget{rasm.Init(&text.Text{String: "Show overlays"})},
			}),
		},
	})
	// #endregion sidebar
	example.Show("sidebar", 400, 240, root)
}

func alternate() {
	// #region sidebar-alternate
	root := rasm.Init(&sidebar.Sidebar{
		Current: 1,
		Content: []rasm.Widget{
			rasm.Init(&panel.Panel{
				Title:    text.Text{String: "Transform"},
				Category: "Item",
				Content: []rasm.Widget{
					rasm.Init(&text.Text{String: "Location: 0, 0, 0"}),
				},
			}),
			rasm.Init(&panel.Panel{
				Title:    text.Text{String: "Display"},
				Category: "View",
				Content:  []rasm.Widget{rasm.Init(&text.Text{String: "Show overlays"})},
			}),
		},
	})
	// #endregion sidebar-alternate
	example.Show("sidebar", 400, 240, root)
}
