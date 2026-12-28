// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-split puts two panels in a split layout.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region tour-split
	left := rasm.Init(
		&panel.Panel{Title: text.Text{Text: "Left"}, Content: []rasm.Widget{rasm.Init(&text.Text{Text: "Left pane"})}},
	)
	right := rasm.Init(
		&panel.Panel{
			Title:   text.Text{Text: "Right"},
			Content: []rasm.Widget{rasm.Init(&text.Text{Text: "Right pane"})},
		},
	)
	panes := rasm.Init(&split.Split{Left: left, Right: right, InitialRatio: 0.4})
	// #endregion tour-split
	example.Show("tour-split", 700, 260, panes)
}
