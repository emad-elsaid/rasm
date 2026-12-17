// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-id-selector selects a material by name and icon.
package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uitemplates "github.com/emad-elsaid/bui-go/ui/templates"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region editor-id-selector
	ids := uitemplates.IDSelector(
		[]string{"Metal", "Glass", "Plastic"},
		"Metal",
		uitemplates.IDSelectorOpts{
			Icon:     "MATERIAL",
			FakeUser: true,
			OnChange: func(name string) {
				fmt.Println("selected", name)
			},
		},
	)
	// #endregion editor-id-selector
	example.Show("editor-id-selector", 460, 160, ids)
}

func alternate() {
	// #region editor-id-selector-alternate
	ids := uitemplates.IDSelector(
		[]string{"Stone", "Wood", "Fabric"},
		"Wood",
		uitemplates.IDSelectorOpts{
			Icon:     "TEXTURE",
			FakeUser: true,
		},
	)
	// #endregion editor-id-selector-alternate
	example.Show("editor-id-selector", 460, 160, ids)
}
