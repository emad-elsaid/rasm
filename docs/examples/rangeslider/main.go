// SPDX-License-Identifier: GPL-3.0-or-later

// Command rangeslider sets a playback interval in frames.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/rangeslider"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region rangeslider
	node := &rangeslider.RangeSlider{Label: text.Text{String: "Playback"}, Low: 24, High: 96, Max: 120, Step: 1}
	// #endregion rangeslider
	example.Show("rangeslider", 440, 110, node)
}
