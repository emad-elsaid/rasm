// Tests for the kernel capabilities across the widget classes.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/canvas"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/hotkey"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubutton"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/popover"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	"github.com/emad-elsaid/bui-go/kit/widgets/split"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/stretchr/testify/require"
)

func rig() (*kit.Context, *kit.Base) {
	kit.SetScale(1)
	kit.MeasureReset()
	root := column.New(column.Opt{}).BaseWidget()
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
		{"text", func() *kit.Base { return text.New("", "", text.Opt{}).BaseWidget() }, kit.CapTextInput},
		{"search", func() *kit.Base { return search.New("", search.Opt{}).BaseWidget() }, kit.CapTextInput},
		{"textarea", func() *kit.Base { return textarea.New("", textarea.Opt{}).BaseWidget() }, kit.CapMultilineInput},
		{
			"number",
			func() *kit.Base { return number.New("", 0, number.Opt{}).BaseWidget() },
			kit.CapTextInput | kit.CapNoIme,
		},
		{
			"slider",
			func() *kit.Base { return slider.New("", 0, slider.Opt{}).BaseWidget() },
			kit.CapTabStop | kit.CapNoIme,
		},
		{"hotkey", func() *kit.Base { return hotkey.New("", "", hotkey.Opt{}).BaseWidget() }, kit.CapNoIme},
		{
			"dropdown",
			func() *kit.Base { return dropdown.New("", nil, "", dropdown.Opt{}).BaseWidget() },
			kit.CapPopupOwner,
		},
		{"enum", func() *kit.Base { return enum.New("", nil, "", enum.Opt{}).BaseWidget() }, kit.CapPopupOwner},
		{
			"menubutton",
			func() *kit.Base { return menubutton.New("", nil, menubutton.Opt{}).BaseWidget() },
			kit.CapPopupOwner,
		},
		{"popover", func() *kit.Base { return popover.New("", popover.Opt{}).BaseWidget() }, kit.CapPopupOwner},
		{"canvas", func() *kit.Base { return canvas.New(canvas.Opt{}).BaseWidget() }, kit.CapCanvas},
		{"split", func() *kit.Base { return split.New(nil, nil, split.Opt{}).BaseWidget() }, kit.CapSplit},
		{"column", func() *kit.Base { return column.New(column.Opt{}).BaseWidget() }, kit.CapColumn},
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

	txt := text.New("", "", text.Opt{})
	txt.Text = "abc"
	root.Add(txt)
	ctx.FocusNode(txt)
	require.Same(t, txt, ctx.Focus.Widget) // a single-line field opens its edit
	ctx.EndEdit(true)

	num := number.New("", 0, number.Opt{})
	root.Add(num)
	ctx.FocusNode(num)
	require.Same(t, num, ctx.Focus.Widget) // a number field opens its edit
	ctx.EndEdit(true)

	sl := slider.New("", 0, slider.Opt{})
	root.Add(sl)
	ctx.FocusNode(sl)
	require.Nil(t, ctx.Focus) // a slider does not activate on focus

	ta := textarea.New("", textarea.Opt{}).BaseWidget()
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
	hot := hotkey.New("", "", hotkey.Opt{})
	require.Nil(t, kit.ImeCompOf(hot.BaseWidget()))
	require.NotNil(t, kit.ImeCompOf(ta)) // the textarea's own composition
}

func TestBeginEditAndEditKey(t *testing.T) {
	ctx, root := rig()
	a := text.New("", "", text.Opt{})
	a.Text = "one"
	root.Add(a)
	b := text.New("", "", text.Opt{})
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
