// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-panel wraps an object form in a panel.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region tour-panel
	form := kit.NewColumn(kit.NewRow(kit.NewLabel("Name", kit.LabelOpts{Fixed: true}),
		text.NewTextField("", "Cube", text.TextOpts{}),
	),
		kit.NewRow(controls.NewButton("OK", controls.ButtonOpts{OnClick: func() {}}),
			controls.NewButton("Cancel", controls.ButtonOpts{OnClick: func() {}}),
		),
	)
	panel := panel.NewPanel("Object", form,
		meter.NewProgress(0.6, meter.ProgressOpts{Text: "60%"}),
	)
	// #endregion tour-panel
	example.Show("tour-panel", 520, 300, panel)
}
