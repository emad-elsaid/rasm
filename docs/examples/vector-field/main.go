// SPDX-License-Identifier: GPL-3.0-or-later

// Command vector-field demonstrates Vector Field.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/vectorfield"
)

func main() {
	// #region vector-field
	size := rasm.Init(
		&vectorfield.VectorField{Title: "Size", Initial: []float64{640, 480}, Axes: "WH", Integer: true, Suffix: " px"},
	)
	// #endregion vector-field
	example.Show("vector-field", 480, 300, size)
}
