// SPDX-License-Identifier: GPL-3.0-or-later

// Command code-editor demonstrates Code Editor.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/codeeditor"
)

func main() {
	// #region code-editor
	editor := rasm.Init(&codeeditor.CodeEditor{
		Text:     "package main\n\nfunc main() {\n    println(42)\n}",
		Rows:     12,
		OnChange: func(source string) { fmt.Println(source) },
	})
	// #endregion code-editor
	example.Show("code-editor", 480, 300, editor)
}
