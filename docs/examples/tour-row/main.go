// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-row places a button and boolean controls in one row.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
)

func main() {
	// #region tour-row
	row := row.New(row.Opt{}, button.New("Save", button.Opt{
		Fixed:   true,
		OnClick: func() {},
	}),
		checkbox.New("Visible", true, checkbox.Opt{}),
		toggle.New("Enabled", true, toggle.Opt{}),
	)
	// #endregion tour-row
	example.Show("tour-row", 500, 100, row)
}
