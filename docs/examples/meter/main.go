// SPDX-License-Identifier: GPL-3.0-or-later

// Command meter shows a reading relative to low, high and optimum values.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/meter"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region meter
	node := rasm.Init(&meter.Meter{Value: 0.72})
	// #endregion meter
	example.Show("meter", 440, 100, node)
}

func alternate() {
	// #region meter-alternate
	node := rasm.Init(&meter.Meter{
		Value:      72,
		Vmax:       100.0,
		HasMax:     true,
		LowLimit:   20.0,
		HasLow:     true,
		HighLimit:  90.0,
		HasHigh:    true,
		Target:     95.0,
		HasOptimum: true,
	})
	// #endregion meter-alternate
	example.Show("meter", 440, 100, node)
}
