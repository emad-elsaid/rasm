// SPDX-License-Identifier: GPL-3.0-or-later

// Command num edits a numeric sample count.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region num
	node := &number.Number{Label: text.Text{String: "Samples"}, Value: 8.0}
	// #endregion num
	example.Show("num", 440, 100, node)
}

func alternate() {
	// #region num-alternate
	node := &number.Number{
		Label:   text.Text{String: "Samples"},
		Value:   8,
		Integer: true,
		Vmin:    1.0,
		HasMin:  true,
		Vmax:    64.0,
		HasMax:  true,
	}
	// #endregion num-alternate
	example.Show("num", 440, 100, node)
}
