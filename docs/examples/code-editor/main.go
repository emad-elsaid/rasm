// SPDX-License-Identifier: GPL-3.0-or-later

// Command code-editor demonstrates Code Editor.
package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/codeeditor"
)

func main() {
	// #region code-editor
	editor := codeeditor.New("package main\n\nfunc main() {\n    println(42)\n}", codeeditor.Opt{
		Rows:     12,
		OnChange: func(source string) { fmt.Println(source) },
	})
	// #endregion code-editor
	example.Show("code-editor", 480, 300, editor)
}
