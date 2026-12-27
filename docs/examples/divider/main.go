// SPDX-License-Identifier: GPL-3.0-or-later

// Command divider displays horizontal drag distance.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/divider"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region divider
	distance := text.New("0 px", text.Opt{})
	grip := rasm.Init(&divider.Divider{
		OnDrag:  func(dx int) { distance.SetText(fmt.Sprintf("%d px", dx)) },
		OnReset: func() { distance.SetText("0 px") },
	})
	root := rasm.Init(&row.Row{Content: []rasm.Widget{text.New("Drag here", text.Opt{}), grip, distance}})
	// #endregion divider
	example.ShowFilled("divider", 440, 120, root)
}
