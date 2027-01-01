// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-path-field presents file and directory paths for editing.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region editor-path-field
	path := rasm.Init(&pathfield.PathField{
		Editor: textfield.TextField{Label: "File", Text: "/home/me/scene.blend"},
		OnBrowse: func(field *pathfield.PathField) {
			field.SetValue("/home/me/example.blend")
		},
	})
	// #endregion editor-path-field
	example.Show("editor-path-field", 460, 140, path)
}

func alternate() {
	// #region editor-path-field-alternate
	path := rasm.Init(&pathfield.PathField{
		Editor:    textfield.TextField{Label: "Directory", Text: "/home/me/projects"},
		Directory: true,
		OnBrowse: func(field *pathfield.PathField) {
			field.SetValue("/home/me/projects/example")
		},
	})
	// #endregion editor-path-field-alternate
	example.Show("editor-path-field", 460, 140, path)
}
