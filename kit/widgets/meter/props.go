// Typed setters and getters for the meter class properties.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import "github.com/emad-elsaid/bui-go/kit"

// MeterSetBounds sets the meter's low, high and optimum marks.
func MeterSetBounds(n *kit.Node, low, high, optimum float64) {
	kit.SetPropNum(n, "low", low)
	kit.SetPropNum(n, "high", high)
	kit.SetPropNum(n, "optimum", optimum)
}

// MeterSetRange sets the meter's first and last values.
func MeterSetRange(n *kit.Node, first, last float64) {
	kit.SetPropNum(n, "first", first)
	kit.SetPropNum(n, "last", last)
}

// MeterSetLow sets the boundary of the low region.
func MeterSetLow(n *kit.Node, v float64) {
	kit.SetPropNum(n, "low", v)
}

// MeterSetHigh sets the boundary of the high region.
func MeterSetHigh(n *kit.Node, v float64) {
	kit.SetPropNum(n, "high", v)
}

// MeterSetOptimum sets the preferred value used to rank regions.
func MeterSetOptimum(n *kit.Node, v float64) {
	kit.SetPropNum(n, "optimum", v)
}

// MeterSetFirst and MeterSetLast set one range end each.
func MeterSetFirst(n *kit.Node, v float64) {
	kit.SetPropNum(n, "first", v)
}

// MeterSetLast sets the upper endpoint of the displayed range.
func MeterSetLast(n *kit.Node, v float64) {
	kit.SetPropNum(n, "last", v)
}
