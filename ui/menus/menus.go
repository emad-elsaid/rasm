// Menus: menu items, header pulldowns and the menu bar.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package menus

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/menus"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/picker"
	. "github.com/emad-elsaid/bui-go/ui/core"
)

// MenuItem is one menu entry; Text "-" is a separator. Description is
// the Python MenuItem's tooltip; the kit has no per-item tooltip slot
// yet, so it is kept on the Go side only.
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

// Checked returns a pointer for MenuItem.Checked.
func Checked(v bool) *bool { return &v }

// MenuSeparator is a separator entry.
func MenuSeparator() MenuItem { return MenuItem{Text: "-"} }

func menuSpec(items []MenuItem) []kit.MenuItem {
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
	Opts
	Icon string
}

// MenuButton is a header pulldown (File, Edit, ...).
func MenuButton(text string, items []MenuItem, o MenuButtonOpts) *kit.Node {
	n := newNode(o.Opts, "menubutton")
	o.Opts.Apply(n)
	n.SetText(text)
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}
	kit.SetMenuItems(n, menuSpec(items))
	return n
}

// MenuBarOpts is MenuBar.
type MenuBarOpts struct {
	Opts
	Right []*kit.Node // components at the right edge
}

// MenuBar is Blender's top bar: pulldowns on the left, Right on the
// right.
func MenuBar(o MenuBarOpts, menus ...*kit.Node) *kit.Node {
	n := newNode(o.Opts, "menubar")
	o.Opts.Apply(n)
	for _, m := range menus {
		n.Add(m)
	}
	for _, c := range o.Right {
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

// MenuShow opens a popup menu from code, Python's Menu.show. A nil
// context opens nothing and returns nil.
func MenuShow(ctx *kit.Context, owner *kit.Node, items []MenuItem, o MenuOpts) *kit.Node {
	if ctx == nil {
		return nil
	}
	spec := menuSpecPick(items, o.OnPick)
	x, y := kit.PlaceNone, kit.PlaceNone
	if o.At != nil {
		x, y = o.At[0], o.At[1]
	}
	return menus.OpenMenu(ctx, owner, spec, o.Title, "", x, y)
}

// PieMenuShow opens a radial menu around the pointer or at (atX, atY),
// Python's PieMenu.show; kit.PlaceNone puts it at the pointer.
func PieMenuShow(ctx *kit.Context, items []MenuItem, title string, atX, atY int) *kit.Node {
	if ctx == nil {
		return nil
	}
	return menus.OpenPie(ctx, menuSpec(items), title, atX, atY)
}

// menuSpecPick is menu_items(items, on_pick): plain items call
// onPick(text); items carrying a callback, ref or popup payload do not.
func menuSpecPick(items []MenuItem, onPick func(text string)) []kit.MenuItem {
	spec := menuSpec(items)
	if onPick == nil {
		return spec
	}
	var walk func(us []MenuItem, ks []kit.MenuItem)
	walk = func(us []MenuItem, ks []kit.MenuItem) {
		for i := range us {
			if ks[i].Fn == nil && ks[i].Ref == nil && us[i].Data == nil &&
				us[i].Text != "-" && us[i].Text != "" {
				text := us[i].Text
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
