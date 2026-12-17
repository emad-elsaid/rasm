// SPDX-License-Identifier: GPL-3.0-or-later

// Command layout-align aligns two stacked buttons inside a box.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/box"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
)

func main() {
	// #region layout-align
	column := column.New(column.Opt{Align: true},
		button.New("One", button.Opt{OnClick: func() {}}),
		button.New("Two", button.Opt{OnClick: func() {}}),
	)
	box := box.New(box.Opt{}, column)
	// #endregion layout-align
	example.Show("layout-align", 320, 180, box)
}
