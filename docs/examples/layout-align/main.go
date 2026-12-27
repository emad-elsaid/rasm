// SPDX-License-Identifier: GPL-3.0-or-later

// Command layout-align aligns two stacked buttons inside a box.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
)

func main() {
	// #region layout-align
	controls := column.New(column.Opt{Align: true},
		button.New("One", button.Opt{OnClick: func() {}}),
		button.New("Two", button.Opt{OnClick: func() {}}),
	)
	group := box.New(box.Opt{}, controls)
	// #endregion layout-align
	example.Show("layout-align", 320, 180, group)
}
