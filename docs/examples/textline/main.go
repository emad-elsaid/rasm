// SPDX-License-Identifier: GPL-3.0-or-later

// Command textline displays a text line.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/textline"
)

func main() {
	// #region textline
	node := textline.New("Save changes")
	// #endregion textline
	example.Show("textline", 440, 120, node)
}
