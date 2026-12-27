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
	left := rasm.Init(&panel.Panel{Title: "Left", Content: []rasm.Widget{text.New("Left pane", text.Opt{})}})
	right := rasm.Init(&panel.Panel{Title: "Right", Content: []rasm.Widget{text.New("Right pane", text.Opt{})}})
	panes := split.New(left, right, split.Opt{Factor: new(0.4)})
	// #endregion tour-split
	example.Show("tour-split", 700, 260, panes)
}
