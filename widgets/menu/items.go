// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Item describes a menu entry or a separator when Text is "-".
type Item struct {
	Text        string
	Icon        *icons.Icon
	Shortcut    string
	Description string
	Checked     *bool // nil: no checkbox; false/true: a checkbox
	Disabled    bool
	OnClick     func()
	Sub         []Item
	Data        any // PopupPick payload
	Ref         any // call event payload when OnClick is nil
}

// Separator is a separator entry.
func Separator() Item {
	return Item{Text: "-"}
}

// rasm.MenuItem has no description slot, so keep it with the row through filtering and submenu copies.
type describedItem struct {
	description string
	data        any
}

// ItemPayload returns the original pick data and accessible description.
func ItemPayload(item rasm.MenuItem) (any, string) {
	if d, ok := item.Data.(describedItem); ok {
		return d.data, d.description
	}

	return item.Data, item.Shortcut
}

// Spec converts menu entries to a kernel menu specification.
func Spec(items []Item) []rasm.MenuItem {
	if len(items) == 0 {
		return nil
	}

	out := make([]rasm.MenuItem, len(items))
	for i, it := range items {
		out[i] = rasm.MenuItem{
			Text:     it.Text,
			Icon:     it.Icon,
			Shortcut: it.Shortcut,
			Checked:  -1,
			Enabled:  1,
			Sub:      Spec(it.Sub),
			Data:     it.Data,
			Ref:      it.Ref,
		}
		if it.Text == "" {
			out[i].Text = "-"
		}

		if it.Description != "" {
			out[i].Data = describedItem{it.Description, it.Data}
		}

		if it.Checked != nil {
			if *it.Checked {
				out[i].Checked = 1
			} else {
				out[i].Checked = 0
			}
		}

		if it.Disabled {
			out[i].Enabled = 0
		}

		if it.OnClick != nil {
			cb := it.OnClick

			out[i].Fn = func(any) { cb() }
		}
	}

	return out
}

// OpenPalette opens a searchable list of leaf commands near the top of the window.
func OpenPalette(ctx *rasm.Context, items []Item, history *RecentSearches) {
	if ctx == nil {
		return
	}

	commands := menuFilterWalk(nil, Spec(items), "", true)
	m := New(commands, Opt{Title: "Type a command…", History: history})

	m.palette = true
	m.place.CaptureKeys = true
	m.place.AtX = max(0, (ctx.WinW-24*rasm.CtxRenderer(ctx).Unit())/2)
	m.place.AtY = ctx.WinH / 8
	ctx.OpenPopup(m, nil, nil)
	menuStep(m, 1)
}

// Show opens a popup menu when the context is non-nil.
func Show(ctx *rasm.Context, w rasm.Widget, items []Item, o Opts) {
	if ctx == nil {
		return
	}

	spec := menuSpecPick(items, o.OnPick)
	x, y := rasm.PlaceNone, rasm.PlaceNone

	if o.At != nil {
		x, y = o.At[0], o.At[1]
	}

	OpenMenu(ctx, w, spec, Opt{Title: o.Title, History: o.History}, x, y)
}

// menuSpecPick calls onPick with the text only for items without a callback, reference or popup payload.
func menuSpecPick(items []Item, onPick func(text string)) []rasm.MenuItem {
	spec := Spec(items)
	if onPick == nil {
		return spec
	}

	var walk func(us []Item, ks []rasm.MenuItem)

	walk = func(us []Item, ks []rasm.MenuItem) {
		for i := range us {
			text := us[i].Text
			unbound := ks[i].Fn == nil && ks[i].Ref == nil && us[i].Data == nil

			if unbound && text != "-" && text != "" {
				ks[i].Fn = func(any) { onPick(text) }
			}

			if len(us[i].Sub) > 0 && i < len(ks) {
				walk(us[i].Sub, ks[i].Sub)
			}
		}
	}
	walk(items, spec)

	return spec
}
