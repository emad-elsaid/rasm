// SPDX-License-Identifier: GPL-3.0-or-later

// Command taginput edits the tags on a project.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/taginput"
)

func main() {
	// #region taginput
	node := rasm.Init(&taginput.TagInput{Initial: []string{"Lighting", "Outdoor"}, Placeholder: "Add a project tag"})
	// #endregion taginput
	example.Show("taginput", 480, 140, node)
}
