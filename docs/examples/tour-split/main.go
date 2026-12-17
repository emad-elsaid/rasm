// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-split puts two panels in a split layout.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region tour-split
	left := panel.NewPanel("Left", kit.NewLabel("Left pane", kit.LabelOpts{}))
	right := panel.NewPanel("Right", kit.NewLabel("Right pane", kit.LabelOpts{}))
	split := kit.NewSplitWith(left, right, kit.SplitOpts{Factor: new(0.4)})
	// #endregion tour-split
	example.Show("tour-split", 700, 260, split)
}
