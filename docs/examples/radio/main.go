// SPDX-License-Identifier: GPL-3.0-or-later

// Command radio demonstrates Radio.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/radio"
)

func main() {
	// #region radio
	option := radio.New()
	option.SetLabel("Use system settings")
	// #endregion radio
	example.Show("radio", 480, 300, option)
}
