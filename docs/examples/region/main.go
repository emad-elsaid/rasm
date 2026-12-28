// SPDX-License-Identifier: GPL-3.0-or-later

// Command region combines a viewport with tool settings in a side region.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region region
	sidebar := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Tool settings"}),
			rasm.Init(&separator.Separator{Line: true}),
			rasm.Init(&text.Text{Text: "Options"}),
		},
	})
	view := rasm.Init(&area.Area{
		EditorName: "Viewport",
		Body: rasm.Init(&column.Column{
			Content: []rasm.Widget{
				rasm.Init(&text.Text{Text: "Main window region"}),
			},
		}),
	})
	view.AddRegion(sidebar, area.RegionOpts{
		Region:    "sidebar",
		Side:      "right",
		Size:      new(180),
		Resizable: new(true),
	})
	// #endregion region
	example.ShowFilled("Region", 680, 360, view)
}

func alternate() {
	// #region region-alternate
	sidebar := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Tool settings"}),
			rasm.Init(&separator.Separator{Line: true}),
			rasm.Init(&text.Text{Text: "Options"}),
		},
	})
	view := rasm.Init(&area.Area{
		EditorName: "Viewport",
		Body: rasm.Init(&column.Column{
			Content: []rasm.Widget{
				rasm.Init(&text.Text{Text: "Main window region"}),
			},
		}),
	})
	view.AddRegion(sidebar, area.RegionOpts{
		Region:    "sidebar",
		Side:      "left",
		Size:      new(240),
		Resizable: new(true),
	})
	// #endregion region-alternate
	example.ShowFilled("Region alternate", 680, 360, view)
}
