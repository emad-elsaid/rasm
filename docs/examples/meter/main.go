// SPDX-License-Identifier: GPL-3.0-or-later

// Command meter shows a reading relative to low, high and optimum values.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/meter"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region meter
	node := meter.New(0.72, meter.Opt{})
	// #endregion meter
	example.Show("meter", 440, 100, node)
}

func alternate() {
	// #region meter-alternate
	node := meter.New(72, meter.Opt{
		Max:     new(100.0),
		Low:     new(20.0),
		High:    new(90.0),
		Optimum: new(95.0),
	})
	// #endregion meter-alternate
	example.Show("meter", 440, 100, node)
}
