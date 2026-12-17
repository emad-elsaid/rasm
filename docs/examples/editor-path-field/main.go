// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-path-field presents file and directory paths for editing.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uitemplates "github.com/emad-elsaid/bui-go/ui/templates"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region editor-path-field
	path := uitemplates.PathField(
		"File", "/home/me/scene.blend",
		uitemplates.PathFieldOpts{Directory: false},
	)
	// #endregion editor-path-field
	example.Show("editor-path-field", 460, 140, path)
}

func alternate() {
	// #region editor-path-field-alternate
	path := uitemplates.PathField(
		"Directory", "/home/me/projects",
		uitemplates.PathFieldOpts{Directory: true},
	)
	// #endregion editor-path-field-alternate
	example.Show("editor-path-field", 460, 140, path)
}
