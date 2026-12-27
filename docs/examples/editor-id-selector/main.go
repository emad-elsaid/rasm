// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-id-selector selects a material by name and icon.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/idselector"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region editor-id-selector
	ids := rasm.Init(&idselector.IDSelector{
		InitialItems:    []string{"Metal", "Glass", "Plastic"},
		Initial:         "Metal",
		Icon:            icons.Material(),
		InitialFakeUser: true,
		OnChange: func(name string) {
			fmt.Println("selected", name)
		},
	})
	// #endregion editor-id-selector
	example.Show("editor-id-selector", 460, 160, ids)
}

func alternate() {
	// #region editor-id-selector-alternate
	ids := rasm.Init(&idselector.IDSelector{
		InitialItems:    []string{"Stone", "Wood", "Fabric"},
		Initial:         "Wood",
		Icon:            icons.Texture(),
		InitialFakeUser: true,
	})
	// #endregion editor-id-selector-alternate
	example.Show("editor-id-selector", 460, 160, ids)
}
