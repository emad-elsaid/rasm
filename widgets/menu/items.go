// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// MenuItem describes a menu entry or a separator when Text is "-".
type MenuItem struct {
	Text        string
	Icon        *icons.Icon
	Shortcut    string
	Description string
	Checked     *bool // nil: no checkbox; false/true: a checkbox
	Disabled    bool
	OnClick     func()
	Sub         []MenuItem
	Data        any // PopupPick payload
	Ref         any // call event payload when OnClick is nil
}

// MenuSeparator is a separator entry.
func MenuSeparator() MenuItem {
	return MenuItem{Text: "-"}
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
func Spec(items []MenuItem) []rasm.MenuItem {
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
func OpenPalette(ctx *rasm.Context, items []MenuItem) {
	if ctx == nil {
		return
	}
	commands := menuFilterWalk(nil, Spec(items), "", true)
	m := New(commands, Opt{Title: "Type a command…"})
	m.palette = true
	m.place.CaptureKeys = true
	m.place.AtX = max(0, (ctx.WinW-24*rasm.CtxRenderer(ctx).Unit())/2)
	m.place.AtY = ctx.WinH / 8
	ctx.OpenPopup(m, nil, nil)
	menuStep(m, 1)
}

// MenuShow opens a popup menu and returns nil without opening one if the context is nil.
func MenuShow(ctx *rasm.Context, w rasm.Widget, items []MenuItem, o MenuOpts) *Menu {
	if ctx == nil {
		return nil
	}
	spec := menuSpecPick(items, o.OnPick)
	x, y := rasm.PlaceNone, rasm.PlaceNone
	if o.At != nil {
		x, y = o.At[0], o.At[1]
	}

	return OpenMenu(ctx, w, spec, o.Title, "", x, y)
}

// menuSpecPick calls onPick with the text only for items without a callback, reference or popup payload.
func menuSpecPick(items []MenuItem, onPick func(text string)) []rasm.MenuItem {
	spec := Spec(items)
	if onPick == nil {
		return spec
	}
	var walk func(us []MenuItem, ks []rasm.MenuItem)
	walk = func(us []MenuItem, ks []rasm.MenuItem) {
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
