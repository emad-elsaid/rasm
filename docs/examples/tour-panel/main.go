// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-panel wraps an object form in a panel.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	// #region tour-panel
	form := column.New(column.Opt{}, row.New(row.Opt{Items: []flex.Item{{}}}, text.New("Name", text.Opt{}),
		textfield.New("", "Cube", textfield.Opt{}),
	),
		row.New(row.Opt{}, button.New("OK", button.Opt{OnClick: func() {}}),
			button.New("Cancel", button.Opt{OnClick: func() {}}),
		),
	)
	object := panel.New("Object", panel.Opt{}, form,
		progress.New(0.6, progress.Opt{Text: "60%"}),
	)
	// #endregion tour-panel
	example.Show("tour-panel", 520, 300, object)
}
