// An external package adds a widget with typed constructors alone.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/canvas"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/hotkey"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubutton"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/popover"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	"github.com/emad-elsaid/bui-go/kit/widgets/split"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/stretchr/testify/require"
)

type dot struct{ kit.Base }

func (*dot) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "plugin-dot"}
}

func (*dot) Measure(*kit.Renderer) (int, int) {
	return 40, 24
}

func (d *dot) Draw(rd *kit.Renderer) {
	rd.FillF(float32(d.X), float32(d.Y), float32(d.W), float32(d.H), kit.RGBA([4]uint8{255, 0, 0, 255}))
}

func newDot() *dot {
	d := &dot{}
	kit.InitBase(d)

	return d
}

func TestInitBase(t *testing.T) {
	t.Run("BaseDefaults", kit.CheckBaseDefaults)

	t.Run("ExternalPluginWidget", func(t *testing.T) {
		n := newDot()
		require.NotNil(t, n)
		require.Equal(t, "plugin-dot", n.Type())
		require.Same(t, n, n.Widget)
		require.Nil(t, n.Parent)
		require.Equal(t, float32(1), n.Weight)

		root := column.New(column.Opt{})
		require.True(t, root.Add(n))
		ctx := kit.NewContext(root)
		defer ctx.Free()

		r := gpu.NewRaster(120, 80)
		ctx.Render(r, 120, 80, true)

		require.Positive(t, n.W)
		require.Positive(t, n.H)
		x, y := n.X+n.W/2, n.Y+n.H/2
		require.Less(t, y*r.Width()+x, len(r.Pixels()))
		pix := r.Pixels()[y*r.Width()+x]
		require.Equal(t, uint32(0x00FF0000), pix, "the plugin's Draw reached the raster")
	})
}

type counterButton struct {
	kit.Base
	clicks int
}

func (*counterButton) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "counter", Flags: kit.ClsInteractive}
}

func newCounterButton() *counterButton {
	b := &counterButton{}
	kit.InitBase(b)

	return b
}

func (b *counterButton) Press(*kit.InputEvent) int {
	b.clicks++
	b.Invalidate()

	return 1
}

func TestBase_Add(t *testing.T) {
	t.Run("TreeInsertion", kit.CheckTreeInsertion)

	t.Run("Reparenting", func(t *testing.T) {
		root := column.New(column.Opt{})
		first := newCounterButton()
		second := newCounterButton()
		require.Equal(t, "counter", first.Type())
		require.Nil(t, first.Parent)
		require.Same(t, first, first.Widget)
		require.Equal(t, float32(1), first.Weight)
		require.True(t, first.Visible() && first.Enabled())
		require.Equal(t, 1, first.Press(nil))
		require.Equal(t, 1, first.clicks)

		ctx := kit.NewContext(root)
		defer ctx.Free()
		first.Weight = 2
		require.False(t, root.Add(&counterButton{}))
		require.True(t, root.Add(first))
		require.True(t, root.Add(second))
		require.Same(t, &first.Base, root.Kids[0])
		require.Same(t, first, root.Child(0))
		require.Equal(t, float32(2), first.Weight)
		ctx.Configure(200, 100)
		ctx.Layout()
		require.Equal(t, 1, ctx.Press(first.X+1, first.Y+1, 0))
		ctx.Release(first.X+1, first.Y+1, 0)
		require.Equal(t, 2, first.clicks)
		require.Zero(t, second.clicks)

		row := row.New(row.Opt{})
		require.True(t, root.Add(row))
		require.True(t, row.Add(first))
		require.Same(t, row.BaseWidget(), first.Parent)
		require.Same(t, row, first.Parent.Widget)
		require.Same(t, first, row.Child(0))
		require.Equal(t, 2, first.clicks)
	})
}

func TestContext_SetHeader(t *testing.T) {
	t.Run("HeaderReplacement", kit.CheckHeaderReplacement)

	t.Run("RootAndHeaderOwnership", func(t *testing.T) {
		root := column.New(column.Opt{})
		header := column.New(column.Opt{})
		ctx := kit.NewContext(root)
		defer ctx.Free()

		ctx.SetHeader(header)
		require.Same(t, ctx, root.CtxRoot)
		require.Same(t, ctx, header.BaseWidget().CtxRoot)
		require.Same(t, root.BaseWidget(), ctx.Root)
		require.Same(t, header.BaseWidget(), ctx.Header)
	})
}

func TestBase_Invalidate(t *testing.T) {
	t.Run("WidgetOperationsAcceptConcreteWidgets", func(t *testing.T) {
		root := column.New(column.Opt{})
		button := newCounterButton()
		require.True(t, root.Add(button))
		ctx := kit.NewContext(root)
		defer ctx.Free()
		ctx.Configure(200, 100)
		ctx.Layout()

		kit.Invalidate(button)
		ctx.LayoutDirty = false
		kit.Relayout(button)
		require.True(t, ctx.LayoutDirty)

		textarea := textarea.New("", textarea.Opt{})
		require.True(t, root.Add(textarea))
		ctx.FocusNode(textarea)
		require.Same(t, textarea.BaseWidget(), ctx.Focus)
	})

	t.Run("InvalidateNilWidgetIsSafe", func(t *testing.T) {
		require.NotPanics(t, func() {
			kit.Invalidate(nil)
			var button *counterButton
			kit.Invalidate(button)
		})
	})
}

func rig() (*kit.Context, *kit.Base) {
	kit.SetScale(1)
	kit.MeasureReset()
	root := column.New(column.Opt{}).BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func TestBase_Has(t *testing.T) {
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

func TestContext_FocusNode(t *testing.T) {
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

func TestBeginEdit(t *testing.T) {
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
