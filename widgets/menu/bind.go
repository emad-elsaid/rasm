// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import "github.com/emad-elsaid/rasm"

// Bind enables context events and opens menus for context clicks.
func Bind(ctx *rasm.Context) {
	var history RecentSearches

	rasm.BindEvent(ctx, rasm.BuiltinKind(rasm.EvContextClick), func(event rasm.Event) {
		openContextMenu(event, &history)
	})
}

// Request carries explicit menu items for a widget-initiated context click.
type Request struct {
	rasm.PointerEvent
	Title string
	Items []rasm.MenuItem
}

func openContextMenu(event rasm.Event, history *RecentSearches) {
	if r, ok := event.(Request); ok {
		if ctx := r.N.Ctx(); ctx != nil {
			OpenMenu(ctx, r.N, r.Items, Opt{Title: r.Title, History: history}, r.X, r.Y)
		}

		return
	}

	e, ok := event.(rasm.PointerEvent)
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

		items := contextItems(n, e.X, e.Y)
		if len(items) == 0 {
			continue
		}

		if inPopup && ctx.Focus != n {
			ctx.ClosePopups()
		}

		var title string

		if c, ok := n.Widget.(interface{ LabelValue() string }); ok {
			title = c.LabelValue()
		}

		OpenMenu(ctx, n, items, Opt{Title: title, History: history}, e.X, e.Y)

		return
	}
}

func contextItems(n *rasm.Base, x, y int) []rasm.MenuItem {
	if provider, ok := n.Widget.(rasm.ContextMenuProvider); ok {
		return provider.ContextItems()
	}

	if items := n.Ctx().TextContextItems(n, x, y); len(items) > 0 {
		return items
	}

	if n.Meta.Flags&rasm.ClsValue != 0 {
		return rasm.ValueContextItems(n)
	}

	return nil
}
