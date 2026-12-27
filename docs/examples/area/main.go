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
	body := rasm.Init(&column.Column{Content: []rasm.Widget{text.New("Editor contents", text.Opt{})}})
	region := rasm.Init(&area.Area{
		EditorName: "Image Editor",
		Body:       body,
		Header: []rasm.Widget{
			text.New("View", text.Opt{}),
			rasm.Init(&separator.Separator{}),
			text.New("Image", text.Opt{}),
		},
	})
	// #endregion area
	example.ShowFilled("Area", 620, 300, region)
}

func alternate() {
	// #region area-alternate
	body := rasm.Init(&column.Column{Content: []rasm.Widget{text.New("Scene contents", text.Opt{})}})
	region := rasm.Init(&area.Area{
		EditorName: "Scene Editor",
		Body:       body,
		Header: []rasm.Widget{
			text.New("Scene", text.Opt{}),
			rasm.Init(&separator.Separator{}),
			text.New("Objects", text.Opt{}),
		},
	})
	// #endregion area-alternate
	example.ShowFilled("Area alternate", 620, 300, region)
}
