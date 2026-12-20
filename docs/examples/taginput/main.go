// SPDX-License-Identifier: GPL-3.0-or-later

// Command taginput edits the tags on a project.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/taginput"
)

func main() {
	// #region taginput
	node := taginput.New([]string{"Lighting", "Outdoor"}, taginput.Opt{
		Placeholder: "Add a project tag",
	})
	// #endregion taginput
	example.Show("taginput", 480, 140, node)
}
