// SPDX-License-Identifier: GPL-3.0-or-later

// Command num edits a numeric sample count.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region num
	node := number.New("Samples", 8.0, number.Opt{})
	// #endregion num
	example.Show("num", 440, 100, node)
}

func alternate() {
	// #region num-alternate
	node := number.New(
		"Samples",
		8,
		number.Opt{
			Integer: true,
			Min:     new(1.0),
			Max:     new(64.0),
		},
	)
	// #endregion num-alternate
	example.Show("num", 440, 100, node)
}
