// SPDX-License-Identifier: GPL-3.0-or-later
package menus

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestChoiceAndMenuMapping(t *testing.T) {
	var picked string
	dd := NewDropdown("Mode", []string{"Object", "Edit", "Sculpt"}, "Edit", DropdownOpts{
		Icons: []string{"X", "Y", "Z"}, OnChange: func(v string) { picked = v },
	})
	require.Equal(t, "dropdown", dd.Type())
	require.Equal(t, "Mode", dd.Label)
	require.Equal(t, []string{"Object", "Edit", "Sculpt"}, dd.Items)
	require.Equal(t, 1, int(dd.Value))
	require.Equal(t, []string{"X", "Y", "Z"}, dd.ItemIconsS)
	require.Equal(t, 1, int(dd.Defval))

	root := kit.NewColumn(dd)
	ctx := kit.NewContext(root)
	Bind(ctx)
	dd.SetValue(2)
	require.Equal(t, "Sculpt", picked)
	_ = ctx

	en := NewEnumRow("Axis", []string{"X", "Y"}, "Y", EnumOpts{Vertical: true, IconOnly: true})
	require.Equal(t, "enum", en.Type())
	require.True(t, en.Vertical)
	require.True(t, en.IconOnly)
	require.Equal(t, 1, int(en.Value))
}

func TestMenuButtonDescriptions(t *testing.T) {
	ctx, root := menuRig(t)
	t.Cleanup(ctx.Free)
	Bind(ctx)
	button := NewMenuButton("File", []MenuItem{{Text: "New", Description: "Create a file"}}, MenuButtonOpts{})
	root.Add(button)
	ctx.Layout()
	button.Press(&kit.InputEvent{})
	menu := kit.As[*Menu](ctx.Popup(0))
	require.NotNil(t, menu)
	var row kit.A11yNode
	require.True(t, menu.A11yItem(0, &row))
	require.Equal(t, "Create a file", row.Description)
	ctx.ClosePopups()

	items := []MenuItem{{Text: "Open", Shortcut: "Ctrl+O", Description: "Open a file"}}
	button.SetMenuItems(items)
	items[0].Description = "changed"
	button.Press(&kit.InputEvent{})
	menu = kit.As[*Menu](ctx.Popup(0))
	require.NotNil(t, menu)
	require.True(t, menu.A11yItem(0, &row))
	require.Equal(t, "Open a file", row.Description)
	require.Equal(t, "Ctrl+O", menu.all[0].Shortcut)
}

func TestMenuSearchPreservesDescriptionAndPickData(t *testing.T) {
	ctx, root := menuRig(t)
	t.Cleanup(ctx.Free)
	owner := NewDropdown("", []string{"One", "Two"}, "One")
	root.Add(owner)
	menu := MenuShow(ctx, owner, []MenuItem{
		{Text: "Numbers", Sub: []MenuItem{{Text: "Two", Data: 1, Description: "Second number"}}},
	}, MenuOpts{})
	ctx.Layout()
	ctx.Key("t", "t", 0)
	var row kit.A11yNode
	require.True(t, menu.A11yItem(0, &row))
	require.Equal(t, "Second number", row.Description)
	ctx.Key("", "Return", 0)
	require.Equal(t, 1, int(owner.Value))
}

func TestMenuPlainItems(t *testing.T) {
	root := kit.NewColumn()
	ctx := kit.NewContext(root)
	Bind(ctx)
	ctx.Configure(200, 200)
	// menuSpecPick assigns Fn only to plain items without their own callback
	spec := menuSpecPick([]MenuItem{
		{Text: "Pick me"},
		{Text: "Quit", OnClick: func() {}},
		MenuSeparator(),
	}, func(text string) { require.Equal(t, "Pick me", text) })
	require.NotNil(t, spec[0].Fn)
	require.NotNil(t, spec[1].Fn)
	require.Nil(t, spec[2].Fn)
}

func TestMenuShowAndPieMenuShow(t *testing.T) {
	root := kit.NewColumn()
	ctx := kit.NewContext(root)
	Bind(ctx)
	ctx.Configure(320, 240)
	var picked string
	menu := MenuShow(ctx, root, []MenuItem{
		{Text: "New"},
		MenuSeparator(),
		{Text: "Quit", OnClick: func() { picked = "quit" }},
	}, MenuOpts{At: &[2]int{10, 10}, OnPick: func(text string) { picked = text }})
	require.NotNil(t, menu)
	require.Equal(t, 1, ctx.PopupCount())
	require.Equal(t, "menu", menu.Type())
	require.Equal(t, "New", MenuRowText(menu, 0))
	require.Equal(t, "-", MenuRowText(menu, 1))

	// lay the popup out before clicking its first row
	r := ctx.Render(gpu.NewRaster(320, 240), 320, 240, true)
	_ = r
	row := MenuRowRect(menu, 0)
	ctx.Press(row.Xmin+4, row.Ymin+row.H()/2, 0)
	ctx.Release(row.Xmin+4, row.Ymin+row.H()/2, 0)
	require.Equal(t, "New", picked)
	require.Equal(t, 0, ctx.PopupCount())

	pie := PieMenuShow(ctx, []MenuItem{{Text: "North"}, {Text: "South"}}, "Mode", 50, 40)
	require.NotNil(t, pie)
	require.Equal(t, 1, ctx.PopupCount())
	ctx.ClosePopups()
}

func TestMenuItemsAndBar(t *testing.T) {
	type token struct{ name string }
	ref1, ref2 := &token{"one"}, &token{"two"}
	data1 := map[string]int{"id": 1}
	subClicks, topClicks := 0, 0
	items := []MenuItem{
		{
			Text: "New", Icon: "FILE", Shortcut: "Ctrl N", Checked: new(bool),
			Data: data1, Ref: ref1, OnClick: func() { topClicks++ },
		},
		{Text: "More", Sub: []MenuItem{
			{Text: "Child", Data: "child", Ref: ref2, OnClick: func() { subClicks++ }},
		}},
		MenuSeparator(),
		{Text: "Off", Disabled: true},
	}
	spec := menuSpec(items)
	require.Len(t, spec, 4)
	require.Equal(t, "New", spec[0].Text)
	require.Equal(t, kit.IconsLookup("FILE"), spec[0].Icon)
	require.Equal(t, "Ctrl N", spec[0].Shortcut)
	require.Equal(t, 0, spec[0].Checked)
	require.Equal(t, 1, spec[0].Enabled)
	require.Equal(t, data1, spec[0].Data)
	require.Same(t, ref1, spec[0].Ref)
	require.Len(t, spec[1].Sub, 1)
	require.Equal(t, "Child", spec[1].Sub[0].Text)
	require.Equal(t, "child", spec[1].Sub[0].Data)
	require.Same(t, ref2, spec[1].Sub[0].Ref)
	require.Equal(t, "-", spec[2].Text)
	require.Equal(t, 0, spec[3].Enabled)
	require.Equal(t, -1, spec[3].Checked)
	spec[0].Fn(nil)
	spec[1].Sub[0].Fn(nil)
	require.Equal(t, 1, topClicks)
	require.Equal(t, 1, subClicks)

	mb := NewMenuButton("File", items, MenuButtonOpts{Icon: "FILE"})
	require.Equal(t, "menubutton", mb.Type())
	require.Equal(t, "File", mb.Text)
	require.Equal(t, kit.IconsLookup("FILE"), mb.Icon)

	right := kit.NewLabel("right", kit.LabelOpts{})
	bar := NewMenuBar(MenuBarOpts{Right: []kit.Widget{right}}, mb,
		NewMenuButton("Edit", nil, MenuButtonOpts{}))
	require.Equal(t, "menubar", bar.Type())
	require.Len(t, bar.Kids, 3)
	require.Zero(t, right.Weight)
}
