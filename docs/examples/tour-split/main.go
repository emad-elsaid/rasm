// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-split puts two panels in a split layout.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/split"
)

func main() {
	// #region tour-split
	left := panel.New("Left", panel.Opt{}, label.New("Left pane", label.Opt{}))
	right := panel.New("Right", panel.Opt{}, label.New("Right pane", label.Opt{}))
	split := split.New(left, right, split.Opt{Factor: new(0.4)})
	// #endregion tour-split
	example.Show("tour-split", 700, 260, split)
}
