// Menus: menu items, header pulldowns and the menu bar.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import "github.com/emad-elsaid/bui-go/kit"

// MenuItem is one menu entry; Text "-" is a separator.
type MenuItem struct {
	Text     string
	Icon     string
	Shortcut string
	Checked  *bool // nil: no checkbox; false/true: a checkbox
	Disabled bool
	OnClick  func()
	Sub      []MenuItem
	Data     any // PopupPick payload
	Ref      any // EV_CALL payload when OnClick is nil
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
	n := kit.NewNode("menubutton")
	o.Opts.apply(n)
	kit.SetStr(n, "text", text)
	if o.Icon != "" {
		kit.SetStr(n, "icon", o.Icon)
	}
	kit.SetMenubuttonItems(n, menuSpec(items))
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
	n := kit.NewNode("menubar")
	o.Opts.apply(n)
	for _, m := range menus {
		n.Add(m)
	}
	for _, c := range o.Right {
		kit.SetNum(c, "weight", 0)
		n.Add(c)
	}
	return n
}
