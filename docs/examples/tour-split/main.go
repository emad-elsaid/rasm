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
	left := &panel.Panel{Title: text.Text{String: "Left"}, Content: []rasm.Widget{&text.Text{String: "Left pane"}}}
	right := &panel.Panel{Title: text.Text{String: "Right"}, Content: []rasm.Widget{&text.Text{String: "Right pane"}}}
	panes := rasm.Init(&split.Split{Left: left, Right: right, InitialRatio: 0.4})
	// #endregion tour-split
	example.Show("tour-split", 700, 260, panes)
}
