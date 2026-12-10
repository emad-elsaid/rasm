// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region editor-path-field
	path := ui.PathField("File", "/home/me/scene.blend", ui.PathFieldOpts{
		Directory: false,
	})
	// #endregion editor-path-field
	example.Show("editor-path-field", 460, 140, path)
}
