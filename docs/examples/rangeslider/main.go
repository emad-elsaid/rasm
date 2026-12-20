// SPDX-License-Identifier: GPL-3.0-or-later

// Command rangeslider sets a playback interval in frames.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/rangeslider"
)

func main() {
	// #region rangeslider
	node := rangeslider.New("Playback", 24, 96, rangeslider.Opt{Max: 120, Step: 1})
	// #endregion rangeslider
	example.Show("rangeslider", 440, 110, node)
}
