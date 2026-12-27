// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-row places a button and boolean controls in one row.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

func main() {
	// #region tour-row
	actions := row.New(row.Opt{Items: []flex.Item{{}}}, button.New("Save", button.Opt{
		OnClick: func() {},
	}),
		checkbox.New("Visible", true, checkbox.Opt{}),
		toggle.New("Enabled", true, toggle.Opt{}),
	)
	// #endregion tour-row
	example.Show("tour-row", 500, 100, actions)
}
