// SPDX-License-Identifier: GPL-3.0-or-later

// Command badge demonstrates Badge.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/badge"
)

func main() {
	// #region badge
	status := rasm.Init(&badge.Badge{Text: "Running"})
	// #endregion badge
	example.Show("badge", 480, 300, status)
}
