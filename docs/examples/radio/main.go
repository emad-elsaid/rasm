// SPDX-License-Identifier: GPL-3.0-or-later

// Command radio demonstrates Radio.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/radio"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region radio
	option := &radio.Radio{Label: text.Text{String: "Use system settings"}}
	// #endregion radio
	example.Show("radio", 480, 300, option)
}
