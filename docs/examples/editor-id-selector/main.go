// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region editor-id-selector
	ids := ui.IDSelector([]string{"Metal", "Glass", "Plastic"}, "Metal", ui.IDSelectorOpts{
		Icon:     "MATERIAL",
		FakeUser: true,
		OnChange: func(name string) {
			fmt.Println("selected", name)
		},
	})
	// #endregion editor-id-selector
	example.Show("editor-id-selector", 460, 160, ids)
}
