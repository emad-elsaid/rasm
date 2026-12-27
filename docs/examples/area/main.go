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
	body := column.New(column.Opt{}, text.New("Editor contents", text.Opt{}))
	region := area.New(
		"Image Editor",
		body,
		area.Opt{
			Header: []rasm.Widget{
				text.New("View", text.Opt{}),
				separator.New(separator.Opt{}),
				text.New("Image", text.Opt{}),
			},
		},
	)
	// #endregion area
	example.ShowFilled("Area", 620, 300, region)
}

func alternate() {
	// #region area-alternate
	body := column.New(
		column.Opt{},
		text.New("Scene contents", text.Opt{}),
	)
	region := area.New(
		"Scene Editor",
		body,
		area.Opt{
			Header: []rasm.Widget{
				text.New("Scene", text.Opt{}),
				separator.New(separator.Opt{}),
				text.New("Objects", text.Opt{}),
			},
		},
	)
	// #endregion area-alternate
	example.ShowFilled("Area alternate", 620, 300, region)
}
