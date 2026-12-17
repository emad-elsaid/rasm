// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-form combines text, numeric and choice fields in a form.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

func main() {
	// #region tour-form
	form := column.New(column.Opt{}, row.New(row.Opt{}, label.New("Name", label.Opt{Fixed: true}),
		text.New("", "Cube", text.Opt{}),
	),
		row.New(row.Opt{}, number.New("Count", 42, number.Opt{Integer: true}),
			dropdown.New("Mode", []string{"Add", "Multiply"}, "Add", dropdown.Opt{}),
		),
		row.New(row.Opt{}, button.New("OK", button.Opt{OnClick: func() {}}),
			button.New("Cancel", button.Opt{OnClick: func() {}}),
		),
	)
	// #endregion tour-form
	example.Show("tour-form", 520, 230, form)
}
