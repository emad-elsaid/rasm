// SPDX-License-Identifier: GPL-3.0-or-later

// Command meter shows a reading relative to low, high and optimum values.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region meter
	node := uiwidgets.Meter(72)
	// #endregion meter
	example.Show("meter", 440, 100, node)
}

func alternate() {
	// #region meter-alternate
	node := uiwidgets.Meter(0.72, uiwidgets.MeterOpts{
		Min:     new(0.0),
		Max:     new(1.0),
		Low:     new(0.2),
		High:    new(0.9),
		Optimum: new(0.85),
	})
	// #endregion meter-alternate
	example.Show("meter", 440, 100, node)
}
