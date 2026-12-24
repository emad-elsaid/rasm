// SPDX-License-Identifier: GPL-3.0-or-later

// Command area builds an editor area with a header and content column.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/separator"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region area
	body := column.New(column.Opt{}, label.New("Editor contents", label.Opt{}))
	area := area.New(
		"Image Editor",
		body,
		area.Opt{
			Header: []rasm.Widget{
				label.New("View", label.Opt{}),
				separator.New(separator.Opt{}),
				label.New("Image", label.Opt{}),
			},
		},
	)
	// #endregion area
	example.ShowFilled("Area", 620, 300, area)
}

func alternate() {
	// #region area-alternate
	body := column.New(
		column.Opt{},
		label.New("Scene contents", label.Opt{}),
	)
	area := area.New(
		"Scene Editor",
		body,
		area.Opt{
			Header: []rasm.Widget{
				label.New("Scene", label.Opt{}),
				separator.New(separator.Opt{}),
				label.New("Objects", label.Opt{}),
			},
		},
	)
	// #endregion area-alternate
	example.ShowFilled("Area alternate", 620, 300, area)
}
