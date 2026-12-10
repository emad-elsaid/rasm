// SPDX-License-Identifier: GPL-3.0-or-later
package editors

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/core"
)

func bind(root *kit.Node) *kit.Context {
	ctx := kit.NewContext(root)
	core.Bind(ctx)
	return ctx
}

func onOff(v bool) float64 {
	if v {
		return 1
	}
	return 0
}
