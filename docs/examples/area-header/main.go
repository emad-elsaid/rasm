// SPDX-License-Identifier: GPL-3.0-or-later

// Command area-header demonstrates Area Header.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/areaheader"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
)

func main() {
	// #region area-header
	header := areaheader.New(areaheader.Opt{},
		label.New("Scene", label.Opt{}),
		separator.New(separator.Opt{Factor: new(1.0)}),
		button.New("Save", button.Opt{}),
	)
	// #endregion area-header
	example.Show("area-header", 480, 300, header)
}
