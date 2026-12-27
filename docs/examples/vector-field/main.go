// SPDX-License-Identifier: GPL-3.0-or-later

// Command vector-field demonstrates Vector Field.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/vectorfield"
)

func main() {
	// #region vector-field
	size := rasm.Init(&vectorfield.VectorField{
		Title: text.Text{Text: "Size"},
		Fields: []number.Number{
			{Label: "W", Value: 640, Integer: true, Suffix: " px"},
			{Label: "H", Value: 480, Integer: true, Suffix: " px"},
		},
	})
	// #endregion vector-field
	example.Show("vector-field", 480, 300, size)
}
