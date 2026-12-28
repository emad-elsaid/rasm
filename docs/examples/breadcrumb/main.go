// SPDX-License-Identifier: GPL-3.0-or-later

// Command breadcrumb navigates up a project path.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/breadcrumb"
)

func main() {
	// #region breadcrumb
	path := []string{"Projects", "Short film", "Scenes", "Opening"}

	var node *breadcrumb.Breadcrumb

	node = rasm.Init(&breadcrumb.Breadcrumb{
		Path: path,
		OnNavigate: func(index int) {
			node.SetPath(path[:index+1])
		},
	})
	// #endregion breadcrumb
	example.Show("breadcrumb", 480, 100, node)
}
