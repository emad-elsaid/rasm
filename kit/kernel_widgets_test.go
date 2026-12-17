// Tests for the kernel capabilities across the widget classes.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

func rig() (*kit.Context, *kit.Base) {
	kit.SetScale(1)
	kit.MeasureReset()
	root := kit.NewColumn().BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func TestCapabilitiesOnBuiltInClasses(t *testing.T) {
	cases := []struct {
		name string
		new  func() *kit.Base
		want kit.Capability
	}{
		{"text", func() *kit.Base { return text.NewText().BaseWidget() }, kit.CapTextInput},
		{"search", func() *kit.Base { return text.NewSearch().BaseWidget() }, kit.CapTextInput},
		{"textarea", func() *kit.Base { return text.NewEmptyTextArea().BaseWidget() }, kit.CapMultilineInput},
		{"number", func() *kit.Base { return number.NewNumber().BaseWidget() }, kit.CapTextInput | kit.CapNoIme},
		{"slider", func() *kit.Base { return number.NewSlider().BaseWidget() }, kit.CapTabStop | kit.CapNoIme},
		{"hotkey", func() *kit.Base { return text.NewHotkey().BaseWidget() }, kit.CapNoIme},
		{"dropdown", func() *kit.Base { return menus.NewEmptyDropdown().BaseWidget() }, kit.CapPopupOwner},
		{"enum", func() *kit.Base { return menus.NewEnum().BaseWidget() }, kit.CapPopupOwner},
		{"menubutton", func() *kit.Base { return menus.NewEmptyMenuButton().BaseWidget() }, kit.CapPopupOwner},
		{"popover", func() *kit.Base { return menus.NewPopover().BaseWidget() }, kit.CapPopupOwner},
		{"canvas", func() *kit.Base { return kit.NewCanvas().BaseWidget() }, kit.CapCanvas},
		{"split", func() *kit.Base { return kit.NewSplit().BaseWidget() }, kit.CapSplit},
		{"column", func() *kit.Base { return kit.NewColumn().BaseWidget() }, kit.CapColumn},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := c.new()
			require.True(t, n.Has(c.want), "%s: want %#x, have %#x", c.name, c.want, n.Meta.Caps)
		})
	}
}

func TestInputCapsDriveFocusAndIME(t *testing.T) {
	ctx, root := rig()

	txt := text.NewText()
	txt.Text = "abc"
	root.Add(txt)
	ctx.FocusNode(txt)
	require.Same(t, txt, ctx.Focus.Widget) // a single-line field opens its edit
	ctx.EndEdit(true)

	num := number.NewNumber()
	root.Add(num)
	ctx.FocusNode(num)
	require.Same(t, num, ctx.Focus.Widget) // a number field opens its edit
	ctx.EndEdit(true)

	sl := number.NewSlider()
	root.Add(sl)
	ctx.FocusNode(sl)
	require.Nil(t, ctx.Focus) // a slider does not activate on focus

	ta := text.NewEmptyTextArea().BaseWidget()
	root.Add(ta)
	ctx.FocusNode(ta)
	require.Same(t, ta, ctx.Focus) // a text area takes the focus
	ctx.EndEdit(true)

	txt.Edit = kit.NewTextEdit(txt.Text, false)
	require.NotNil(t, kit.ImeCompOf(txt.BaseWidget()))
	num.Edit = kit.NewTextEdit("1", false)
	require.Nil(t, kit.ImeCompOf(num.BaseWidget()))
	sl.Edit = kit.NewTextEdit("0", false)
	require.Nil(t, kit.ImeCompOf(sl.BaseWidget()))
	hot := text.NewHotkey()
	require.Nil(t, kit.ImeCompOf(hot.BaseWidget()))
	require.NotNil(t, kit.ImeCompOf(ta)) // the textarea's own composition
}

func TestBeginEditAndEditKey(t *testing.T) {
	ctx, root := rig()
	a := text.NewText()
	a.Text = "one"
	root.Add(a)
	b := text.NewText()
	b.Text = "two"
	root.Add(b)

	kit.BeginEdit(a, a.Text, true)
	require.Same(t, a, ctx.Focus.Widget)
	require.NotNil(t, a.Edit)

	kit.EditNext(a, 1) // Tab: the next editable field activates
	require.Same(t, b, ctx.Focus.Widget)
	require.NotNil(t, b.Edit)

	require.Equal(t, 1, kit.EditKey(b, &kit.InputEvent{Keysym: "Return"}))
	require.Nil(t, ctx.Focus)
	require.Nil(t, b.Edit)
}
