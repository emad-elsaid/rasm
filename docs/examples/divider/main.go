// SPDX-License-Identifier: GPL-3.0-or-later

// Command divider displays horizontal drag distance.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/divider"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/row"
)

func main() {
	// #region divider
	distance := label.New("0 px", label.Opt{})
	grip := divider.New(divider.Opt{
		OnDrag:  func(dx int) { distance.SetText(fmt.Sprintf("%d px", dx)) },
		OnReset: func() { distance.SetText("0 px") },
	})
	root := row.New(row.Opt{}, label.New("Drag here", label.Opt{}), grip, distance)
	// #endregion divider
	example.ShowFilled("divider", 440, 120, root)
}
