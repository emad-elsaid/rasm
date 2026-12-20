// SPDX-License-Identifier: GPL-3.0-or-later

// Command vector-field demonstrates Vector Field.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/vectorfield"
)

func main() {
	// #region vector-field
	size := vectorfield.New("Size", []float64{640, 480}, vectorfield.Opt{
		Axes: "WH", Integer: true, Suffix: " px",
	})
	// #endregion vector-field
	example.Show("vector-field", 480, 300, size)
}
