// SPDX-License-Identifier: GPL-3.0-or-later

// Command area builds an editor area with a header and content column.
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

	// #region area
	body := rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{Text: "Editor contents"})}})
	region := rasm.Init(&area.Area{
		EditorName: "Image Editor",
		Body:       body,
		Header: []rasm.Widget{
			rasm.Init(&text.Text{Text: "View"}),
			rasm.Init(&separator.Separator{}),
			rasm.Init(&text.Text{Text: "Image"}),
		},
	})
	// #endregion area
	example.ShowFilled("Area", 620, 300, region)
}

func alternate() {
	// #region area-alternate
	body := rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{Text: "Scene contents"})}})
	region := rasm.Init(&area.Area{
		EditorName: "Scene Editor",
		Body:       body,
		Header: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Scene"}),
			rasm.Init(&separator.Separator{}),
			rasm.Init(&text.Text{Text: "Objects"}),
		},
	})
	// #endregion area-alternate
	example.ShowFilled("Area alternate", 620, 300, region)
}
