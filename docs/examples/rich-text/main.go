// SPDX-License-Identifier: GPL-3.0-or-later

// Command rich-text demonstrates Rich Text.
package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/richtext"
)

func main() {
	// #region rich-text
	status := richtext.New([]richtext.Run{
		{Text: "Build passed. ", Bold: true},
		{Text: "View log", Link: "/build/42"},
	}, richtext.Opt{OnLink: func(target string) { fmt.Println(target) }})
	// #endregion rich-text
	example.Show("rich-text", 480, 300, status)
}
