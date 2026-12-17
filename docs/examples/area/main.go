// SPDX-License-Identifier: GPL-3.0-or-later

// Command area builds an editor area with a header and content column.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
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
			Header: []kit.Widget{
				label.New("View", label.Opt{}),
				separator.New(separator.Opt{}),
				label.New("Image", label.Opt{}),
			},
		},
	)
	// #endregion area
	example.Show("Area", 620, 300, area)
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
			Header: []kit.Widget{
				label.New("Scene", label.Opt{}),
				separator.New(separator.Opt{}),
				label.New("Objects", label.Opt{}),
			},
		},
	)
	// #endregion area-alternate
	example.Show("Area alternate", 620, 300, area)
}
