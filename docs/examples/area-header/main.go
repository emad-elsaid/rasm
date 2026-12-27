// SPDX-License-Identifier: GPL-3.0-or-later

// Command area-header demonstrates Area Header.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region area-header
	header := rasm.Init(&areaheader.Areaheader{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Scene"}),
			rasm.Init(&separator.Separator{Factor: 1.0}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "Save"}}),
		},
	})
	// #endregion area-header
	example.Show("area-header", 480, 300, header)
}
