// SPDX-License-Identifier: GPL-3.0-or-later

// Command badge demonstrates Badge.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/badge"
)

func main() {
	// #region badge
	status := badge.New("Running", badge.Opt{})
	// #endregion badge
	example.Show("badge", 480, 300, status)
}
