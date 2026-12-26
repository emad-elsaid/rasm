// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-form combines text, numeric and choice fields in a form.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	// #region tour-form
	form := column.New(column.Opt{}, row.New(row.Opt{Items: []flex.Item{{}}}, text.New("Name", text.Opt{}),
		textfield.New("", "Cube", textfield.Opt{}),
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
