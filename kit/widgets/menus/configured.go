// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import "github.com/emad-elsaid/bui-go/kit"

// MenuItem describes a menu entry or a separator when Text is "-".
type MenuItem struct {
	Text        string
	Icon        string
	Shortcut    string
	Description string
	Checked     *bool // nil: no checkbox; false/true: a checkbox
	Disabled    bool
	OnClick     func()
	Sub         []MenuItem
	Data        any // PopupPick payload
	Ref         any // EV_CALL payload when OnClick is nil
}

// MenuSeparator is a separator entry.
func MenuSeparator() MenuItem {
	return MenuItem{Text: "-"}
}

// kit.MenuItem has no description slot, so keep it with the row through filtering and submenu copies.
type describedItem struct {
	description string
	data        any
}

func itemPayload(item kit.MenuItem) (any, string) {
	if d, ok := item.Data.(describedItem); ok {
		return d.data, d.description
	}

	return item.Data, item.Shortcut
}

func menuSpec(items []MenuItem) []kit.MenuItem {
	if len(items) == 0 {
		return nil
	}

	out := make([]kit.MenuItem, len(items))
	for i, it := range items {
		out[i] = kit.MenuItem{
			Text:     it.Text,
			Icon:     kit.IconsLookup(it.Icon),
			Shortcut: it.Shortcut,
			Checked:  -1,
			Enabled:  1,
			Sub:      menuSpec(it.Sub),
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

// MenuButtonOpts is MenuButton.
type MenuButtonOpts struct {
	kit.Opts
	Icon string
}

// NewMenuButton is a header pulldown (File, Edit, ...).
func NewMenuButton(text string, items []MenuItem, o MenuButtonOpts) *Menubutton {
	button := NewEmptyMenuButton()
	o.Apply(button)
	button.SetText(text)
	if o.Icon != "" {
		button.SetIconName(o.Icon)
	}
	button.SetMenuItems(items)

	return button
}

// MenuBarOpts is MenuBar.
type MenuBarOpts struct {
	kit.Opts
	Right []kit.Widget // components at the right edge
}

// NewMenuBar is Blender's top bar: pulldowns on the left, Right on the right.
func NewMenuBar(o MenuBarOpts, items ...kit.Widget) *Menubar {
	n := NewEmptyMenuBar()
	o.Apply(n)

	for _, m := range items {
		n.Add(m)
	}

	for _, w := range o.Right {
		c := kit.BaseOf(w)
		if c != nil {
			c.SetWeight(float32(0))
			n.Add(c)
		}
	}

	return n
}

// MenuOpts is MenuShow.
type MenuOpts struct {
	Title  string
	At     *[2]int           // nil: below the owner
	OnPick func(text string) // items without OnClick, Ref or Data
}

// MenuShow opens a popup menu from code, upstream's Menu.show. A nil context opens nothing and returns nil.
func MenuShow(ctx *kit.Context, w kit.Widget, items []MenuItem, o MenuOpts) *Menu {
	if ctx == nil {
		return nil
	}
	spec := menuSpecPick(items, o.OnPick)
	x, y := kit.PlaceNone, kit.PlaceNone
	if o.At != nil {
		x, y = o.At[0], o.At[1]
	}

	return OpenMenu(ctx, w, spec, o.Title, "", x, y)
}

// PieMenuShow opens a radial menu around the pointer or at (atX, atY), upstream's PieMenu.show; kit.PlaceNone puts it at the pointer.
func PieMenuShow(ctx *kit.Context, items []MenuItem, title string, atX, atY int) *Pie {
	if ctx == nil {
		return nil
	}

	return OpenPie(ctx, menuSpec(items), title, atX, atY)
}

// menuSpecPick is menu_items(items, on_pick): plain items call onPick(text); items carrying a callback, ref or popup payload do not.
func menuSpecPick(items []MenuItem, onPick func(text string)) []kit.MenuItem {
	spec := menuSpec(items)
	if onPick == nil {
		return spec
	}
	var walk func(us []MenuItem, ks []kit.MenuItem)
	walk = func(us []MenuItem, ks []kit.MenuItem) {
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
