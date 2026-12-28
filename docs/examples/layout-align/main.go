// SPDX-License-Identifier: GPL-3.0-or-later

// Command layout-align aligns two stacked buttons inside a box.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region layout-align
	controls := rasm.Init(&column.Column{
		Align: true,
		Content: []rasm.Widget{
			rasm.Init(&button.Button{Caption: text.Text{Text: "One"}, OnClick: func() {}}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "Two"}, OnClick: func() {}}),
		},
	})
	group := rasm.Init(&box.Box{Content: []rasm.Widget{controls}})
	// #endregion layout-align
	example.Show("layout-align", 320, 180, group)
}
