// SPDX-License-Identifier: GPL-3.0-or-later

// Command breadcrumb navigates up a project path.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/breadcrumb"
)

func main() {
	// #region breadcrumb
	path := []string{"Projects", "Short film", "Scenes", "Opening"}
	var node *breadcrumb.Breadcrumb
	node = breadcrumb.New(path, breadcrumb.Opt{
		OnNavigate: func(index int) {
			node.SetPath(path[:index+1])
		},
	})
	// #endregion breadcrumb
	example.Show("breadcrumb", 480, 100, node)
}
