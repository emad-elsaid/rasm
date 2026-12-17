// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-panel wraps an object form in a panel.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/progress"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

func main() {
	// #region tour-panel
	form := column.New(column.Opt{}, row.New(row.Opt{}, label.New("Name", label.Opt{Fixed: true}),
		text.New("", "Cube", text.Opt{}),
	),
		row.New(row.Opt{}, button.New("OK", button.Opt{OnClick: func() {}}),
			button.New("Cancel", button.Opt{OnClick: func() {}}),
		),
	)
	panel := panel.New("Object", panel.Opt{}, form,
		progress.New(0.6, progress.Opt{Text: "60%"}),
	)
	// #endregion tour-panel
	example.Show("tour-panel", 520, 300, panel)
}
