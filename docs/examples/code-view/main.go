// SPDX-License-Identifier: GPL-3.0-or-later

// Command code-view demonstrates Code View.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/codeview"
)

func main() {
	// #region code-view
	snippet := codeview.New("fmt.Println(42)", codeview.Opt{
		Language: "go", LineNumbers: true, MaxLines: 6,
	})
	// #endregion code-view
	example.Show("code-view", 480, 300, snippet)
}
