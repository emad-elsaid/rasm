// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-tabs separates object settings from a preview.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	// #region tour-tabs
	form := column.New(column.Opt{}, row.New(row.Opt{Items: []flex.Item{{}}}, text.New("Name", text.Opt{}),
		textfield.New("", "Cube", textfield.Opt{}),
	),
		row.New(row.Opt{}, button.New("Apply", button.Opt{OnClick: func() {}})),
	)
	preview := column.New(column.Opt{}, text.New("Preview", text.Opt{Bold: true}),
		progress.New(0.65, progress.Opt{Text: "65%"}),
	)
	pages := tabs.New([]tabs.Tab{
		{Title: "Object", Page: form},
		{Title: "Preview", Page: preview},
	}, tabs.Opt{})
	// #endregion tour-tabs
	example.Show("tour-tabs", 540, 300, pages)
}
