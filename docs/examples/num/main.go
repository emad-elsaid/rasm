// SPDX-License-Identifier: GPL-3.0-or-later

// Command num edits a numeric sample count.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/number"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region num
	node := number.NewNum("Samples", 8.0)
	// #endregion num
	example.Show("num", 440, 100, node)
}

func alternate() {
	// #region num-alternate
	node := number.NewNum(
		"Samples",
		8,
		number.NumberOpts{
			Min: new(1.0),
			Max: new(64.0),
		},
	)
	// #endregion num-alternate
	example.Show("num", 440, 100, node)
}
