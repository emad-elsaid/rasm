// SPDX-License-Identifier: GPL-3.0-or-later
package templates

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/core"
)

func bind(root *kit.Node) *kit.Context {
	ctx := kit.NewContext(root)
	core.Bind(ctx)
	return ctx
}
