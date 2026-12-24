// SPDX-License-Identifier: GPL-3.0-or-later

// Command area-header demonstrates Area Header.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/separator"
)

func main() {
	// #region area-header
	header := areaheader.New(rasm.Opt{},
		label.New("Scene", label.Opt{}),
		separator.New(separator.Opt{Factor: new(1.0)}),
		button.New("Save", button.Opt{}),
	)
	// #endregion area-header
	example.Show("area-header", 480, 300, header)
}
