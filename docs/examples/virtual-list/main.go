// SPDX-License-Identifier: GPL-3.0-or-later

// Command virtual-list demonstrates Virtual List.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
)

func main() {
	// #region virtual-list
	history := rasm.Init(&virtuallist.VirtualList{
		Count: 10000,
		Build: func(i int) rasm.Widget {
			return rasm.Init(&text.Text{Text: fmt.Sprintf("Record %d", i+1)})
		},
		Height:    160,
		Estimate:  24,
		FollowEnd: true,
	})
	// #endregion virtual-list
	example.Show("virtual-list", 480, 300, history)
}
