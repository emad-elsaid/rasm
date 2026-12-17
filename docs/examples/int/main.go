// SPDX-License-Identifier: GPL-3.0-or-later

// Command int edits a copy count with an optional unit suffix.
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
	// #region int
	node := number.New("Copies", 3, number.Opt{Integer: true})
	// #endregion int
	example.Show("int", 440, 100, node)
}

func alternate() {
	// #region int-alternate
	node := number.New("Copies", 3, number.Opt{
		Integer: true,
		Min:     new(1.0),
		Max:     new(20.0),
		Suffix:  " copies",
	})
	// #endregion int-alternate
	example.Show("int", 440, 100, node)
}
