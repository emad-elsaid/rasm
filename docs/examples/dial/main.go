// SPDX-License-Identifier: GPL-3.0-or-later

// Command dial adjusts rotation in five-degree increments.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/dial"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region dial
	node := &dial.Dial{Label: text.Text{String: "Rotation"}, Value: 45, Vmin: -180, Vmax: 180, Step: 5, Suffix: "°"}
	// #endregion dial
	example.Show("dial", 240, 200, node)
}
