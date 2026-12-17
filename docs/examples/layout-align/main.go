// SPDX-License-Identifier: GPL-3.0-or-later

// Command layout-align aligns two stacked buttons inside a box.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region layout-align
	column := kit.NewColumnWith(kit.StackOpts{Align: true},
		controls.NewButton("One", controls.ButtonOpts{OnClick: func() {}}),
		controls.NewButton("Two", controls.ButtonOpts{OnClick: func() {}}),
	)
	box := kit.NewBox(column)
	// #endregion layout-align
	example.Show("layout-align", 320, 180, box)
}
