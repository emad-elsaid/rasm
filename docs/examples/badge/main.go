// SPDX-License-Identifier: GPL-3.0-or-later

// Command badge demonstrates Badge.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region badge
	status := &badge.Badge{Caption: text.Text{Text: "Running"}}
	// #endregion badge
	example.Show("badge", 480, 300, status)
}
