// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-path-field presents file and directory paths for editing.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region editor-path-field
	path := rasm.Init(&pathfield.PathField{Label: "File", Initial: "/home/me/scene.blend"})
	// #endregion editor-path-field
	example.Show("editor-path-field", 460, 140, path)
}

func alternate() {
	// #region editor-path-field-alternate
	path := rasm.Init(&pathfield.PathField{Label: "Directory", Initial: "/home/me/projects", Directory: true})
	// #endregion editor-path-field-alternate
	example.Show("editor-path-field", 460, 140, path)
}
