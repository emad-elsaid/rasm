// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"

	uitemplates "github.com/emad-elsaid/bui-go/ui/templates"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region editor-id-selector
	ids := uitemplates.IDSelector([]string{"Metal", "Glass", "Plastic"}, "Metal", uitemplates.IDSelectorOpts{
		Icon:     "MATERIAL",
		FakeUser: true,
		OnChange: func(name string) {
			fmt.Println("selected", name)
		},
	})
	// #endregion editor-id-selector
	example.Show("editor-id-selector", 460, 160, ids)
}
