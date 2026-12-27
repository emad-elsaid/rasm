// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-tabs separates object settings from a preview.
package main

import (
	"github.com/emad-elsaid/rasm"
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
	form := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Items: []flex.Item{{}},
				Content: []rasm.Widget{
					rasm.Init(&text.Text{Text: "Name"}),
					rasm.Init(&textfield.TextField{Text: "Cube"}),
				},
			}),
			rasm.Init(&row.Row{Content: []rasm.Widget{rasm.Init(&button.Button{Caption: text.Text{Text: "Apply"}, OnClick: func() {}})}}),
		},
	})
	preview := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Preview", Bold: true}),
			rasm.Init(&progress.Progress{Factor: 0.65, Text: "65%"}),
		},
	})
	pages := rasm.Init(&tabs.Tabs{
		Tabs: []tabs.Tab{
			{Title: "Object", Page: form},
			{Title: "Preview", Page: preview},
		},
	})
	// #endregion tour-tabs
	example.Show("tour-tabs", 540, 300, pages)
}
