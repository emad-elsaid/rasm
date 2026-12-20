// SPDX-License-Identifier: GPL-3.0-or-later

// Command markdown demonstrates Markdown.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/markdown"
)

func main() {
	// #region markdown
	doc := markdown.New(
		"## Results\n\n**4** checks passed.\n\n```go\nrun()\n```",
		markdown.Opt{LineNumbers: true, MaxCodeLines: 8},
	)
	// #endregion markdown
	example.Show("markdown", 480, 300, doc)
}
