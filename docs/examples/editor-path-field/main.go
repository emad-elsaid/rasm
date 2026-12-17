// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-path-field presents file and directory paths for editing.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/pathfield"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region editor-path-field
	path := pathfield.New(
		"File", "/home/me/scene.blend",
		pathfield.Opt{Directory: false},
	)
	// #endregion editor-path-field
	example.Show("editor-path-field", 460, 140, path)
}

func alternate() {
	// #region editor-path-field-alternate
	path := pathfield.New(
		"Directory", "/home/me/projects",
		pathfield.Opt{Directory: true},
	)
	// #endregion editor-path-field-alternate
	example.Show("editor-path-field", 460, 140, path)
}
