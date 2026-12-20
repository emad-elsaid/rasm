// SPDX-License-Identifier: GPL-3.0-or-later

// Command dial adjusts rotation in five-degree increments.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/dial"
)

func main() {
	// #region dial
	node := dial.New("Rotation", 45, dial.Opt{Min: -180, Max: 180, Step: 5, Suffix: "°"})
	// #endregion dial
	example.Show("dial", 240, 200, node)
}
