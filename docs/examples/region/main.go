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
	sidebar := &column.Column{
		Content: []rasm.Widget{
			&text.Text{String: "Tool settings"},
			&separator.Separator{Line: true},
			&text.Text{String: "Options"},
		},
	}
	view := &area.Area{
		EditorName: "Viewport",
		Body: &column.Column{
			Content: []rasm.Widget{
				&text.Text{String: "Main window region"},
			},
		},
		Regions: []*area.Region{{Content: sidebar, Type: area.RgnUI, Size: 180}},
	}
	// #endregion region
	example.ShowFilled("Region", 680, 360, view)
}

func alternate() {
	// #region region-alternate
	sidebar := &column.Column{
		Content: []rasm.Widget{
			&text.Text{String: "Tool settings"},
			&separator.Separator{Line: true},
			&text.Text{String: "Options"},
		},
	}
	view := rasm.Init(&area.Area{
		EditorName: "Viewport",
		Body: &column.Column{
			Content: []rasm.Widget{
				&text.Text{String: "Main window region"},
			},
		},
	})
	view.AddRegion(&area.Region{
		Content: sidebar, Type: area.RgnUI, Alignment: area.RgnAlignLeft, Size: 240,
	})
	// #endregion region-alternate
	example.ShowFilled("Region alternate", 680, 360, view)
}
