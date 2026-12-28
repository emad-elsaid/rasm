// SPDX-License-Identifier: GPL-3.0-or-later

// Command code-view demonstrates Code View.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/codeview"
)

func main() {
	// #region code-view
	snippet := rasm.Init(&codeview.Codeview{Source: "fmt.Println(42)", Language: "go", LineNumbers: true, MaxLines: 6})
	// #endregion code-view
	example.Show("code-view", 480, 300, snippet)
}
