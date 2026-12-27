// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-id-selector selects a material by name and icon.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/idselector"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region editor-id-selector
	ids := rasm.Init(&idselector.IDSelector{
		Browse: dropdown.Dropdown{
			Items:     []string{"Metal", "Glass", "Plastic"},
			ItemIcons: []icons.Icon{icons.Material(), icons.Material(), icons.Material()},
		},
		Name:     textfield.TextField{Text: "Metal"},
		FakeUser: toggle.Toggle{Value: 1},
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
		Browse: dropdown.Dropdown{
			Items:     []string{"Stone", "Wood", "Fabric"},
			ItemIcons: []icons.Icon{icons.Texture(), icons.Texture(), icons.Texture()},
		},
		Name:     textfield.TextField{Text: "Wood"},
		FakeUser: toggle.Toggle{Value: 1},
	})
	// #endregion editor-id-selector-alternate
	example.Show("editor-id-selector", 460, 160, ids)
}
