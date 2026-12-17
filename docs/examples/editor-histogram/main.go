// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-histogram plots 64 bins for one or three channels.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/coloreditors"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region editor-histogram
	bins := make([]float64, 0, 64)

	for i := range 64 {
		v := 0.15 + 0.75*float64((i*7)%23)/23
		bins = append(bins, v)
	}
	hist := coloreditors.NewHistogramView(bins, coloreditors.HistogramOpts{})
	// #endregion editor-histogram
	example.Show("editor-histogram", 440, 240, hist)
}

func alternate() {
	// #region editor-histogram-alternate
	bins := make([]float64, 0, 3*64)

	for i := range 64 {
		v := 0.15 + 0.75*float64((i*7)%23)/23
		bins = append(bins, v*0.4, v*0.7, v)
	}
	hist := coloreditors.NewHistogramView(bins, coloreditors.HistogramOpts{
		Height:   new(5.0),
		Channels: 3,
	})
	// #endregion editor-histogram-alternate
	example.Show("editor-histogram", 440, 240, hist)
}
