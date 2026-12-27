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
				Title:    "Transform",
				Category: "Item",
				Content: []rasm.Widget{
					text.New("Location: 0, 0, 0",
						text.Opt{}),
				},
			}),
			rasm.Init(&panel.Panel{
				Title:    "Display",
				Category: "View",
				Content:  []rasm.Widget{text.New("Show overlays", text.Opt{})},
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
				Title:    "Transform",
				Category: "Item",
				Content: []rasm.Widget{
					text.New("Location: 0, 0, 0",
						text.Opt{}),
				},
			}),
			rasm.Init(&panel.Panel{
				Title:    "Display",
				Category: "View",
				Content:  []rasm.Widget{text.New("Show overlays", text.Opt{})},
			}),
		},
	})
	// #endregion sidebar-alternate
	example.Show("sidebar", 400, 240, root)
}
