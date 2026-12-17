// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import "github.com/emad-elsaid/bui-go/kit"

// Bind enables context events and supplies the default menu opener when needed.
func Bind(ctx *kit.Context) {
	if ctx != nil && ctx.ContextMenuOpener == nil {
		ctx.ContextMenuOpener = openContextMenu
	}
	kit.Bind(ctx)
}

func openContextMenu(
	ctx *kit.Context,
	owner *kit.Base,
	items []kit.MenuItem,
	title, current string,
	x, y int,
) *kit.Base {
	return &OpenMenu(ctx, owner, items, title, current, x, y).Base
}
