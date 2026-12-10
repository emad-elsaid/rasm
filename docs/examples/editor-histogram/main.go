// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region editor-histogram
	bins := make([]float64, 0, 3*64)
	for i := 0; i < 64; i++ {
		v := 0.15 + 0.75*float64((i*7)%23)/23
		bins = append(bins, v*0.4, v*0.7, v)
	}
	hist := ui.Histogram(bins, ui.HistogramOpts{
		Height:   ui.Ptr(5.0),
		Channels: 3,
	})
	// #endregion editor-histogram
	example.Show("editor-histogram", 440, 240, hist)
}
