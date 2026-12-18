// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import "github.com/emad-elsaid/bui-go/kit"

// Bind enables context events and opens menus for context clicks.
func Bind(ctx *kit.Context) {
	kit.BindEvent(ctx, kit.EvContextClick, openContextMenu)
}

// Request carries explicit menu items for a widget-initiated context click.
type Request struct {
	kit.PointerEvent
	Title string
	Items []kit.MenuItem
}

func openContextMenu(event kit.Event) {
	if r, ok := event.(Request); ok {
		if ctx := r.N.Ctx(); ctx != nil {
			OpenMenu(ctx, r.N, r.Items, r.Title, "", r.X, r.Y)
		}

		return
	}
	e, ok := event.(kit.PointerEvent)
	if !ok || e.N == nil {
		return
	}
	ctx := e.N.Ctx()
	if ctx == nil {
		return
	}
	inPopup := ctx.PopupCount() != 0

	for n := range e.N.Lineage() {
		if !n.Enabled() || ctx.PopupIndex(n) >= 0 {
			continue
		}
		items := contextItems(n)
		if len(items) == 0 {
			continue
		}
		if inPopup {
			ctx.ClosePopups()
		}
		var title string
		if c, ok := n.Widget.(interface{ LabelValue() string }); ok {
			title = c.LabelValue()
		}
		OpenMenu(ctx, n, items, title, "", e.X, e.Y)

		return
	}
}

func contextItems(n *kit.Base) []kit.MenuItem {
	if provider, ok := n.Widget.(kit.ContextMenuProvider); ok {
		const maxContextItems = 16
		items := provider.ContextItems()

		return items[:min(len(items), maxContextItems)]
	}
	if n.Meta.Flags&kit.ClsValue != 0 {
		return kit.ValueContextItems(n)
	}

	return nil
}
