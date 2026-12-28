// SPDX-License-Identifier: GPL-3.0-or-later

// Command int edits a copy count with an optional unit suffix.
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

	// #region int
	node := &number.Number{Label: text.Text{String: "Copies"}, Value: 3, Integer: true}
	// #endregion int
	example.Show("int", 440, 100, node)
}

func alternate() {
	// #region int-alternate
	node := &number.Number{
		Label:   text.Text{String: "Copies"},
		Value:   3,
		Integer: true,
		Vmin:    1.0,
		HasMin:  true,
		Vmax:    20.0,
		HasMax:  true,
		Suffix:  " copies",
	}
	// #endregion int-alternate
	example.Show("int", 440, 100, node)
}
