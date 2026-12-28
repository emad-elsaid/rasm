// SPDX-License-Identifier: GPL-3.0-or-later

// Command markdown demonstrates Markdown.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/markdown"
)

func main() {
	// #region markdown
	doc := rasm.Init(&markdown.Markdown{
		Source:       "## Results\n\n**4** checks passed.\n\n```go\nrun()\n```",
		LineNumbers:  true,
		MaxCodeLines: 8,
	})
	// #endregion markdown
	example.Show("markdown", 480, 300, doc)
}
