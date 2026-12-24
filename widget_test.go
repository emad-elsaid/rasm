// SPDX-License-Identifier: GPL-3.0-or-later

// An external package adds a widget with typed constructors alone.

package rasm_test

import (
	"testing"

	engine "github.com/emad-elsaid/rasm/text"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/canvas"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/stretchr/testify/require"
)

type dot struct{ rasm.Base }

func (*dot) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "plugin-dot"}
}

func (*dot) Measure(*rasm.Renderer) (float32, float32) {
	return 40, 24
}

func (d *dot) Draw(rd *rasm.Renderer) {
	rd.FillF(float32(d.X), float32(d.Y), float32(d.W), float32(d.H), colors.RGBA([4]uint8{255, 0, 0, 255}))
}

func newDot() *dot {
	d := &dot{}
	rasm.InitBase(d)

	return d
}

type counterButton struct {
	rasm.Base
	clicks   int
	releases int
}

func (b *counterButton) Release(*input.Event) int {
	b.releases++

	return 1
}

func (*counterButton) Measure(*rasm.Renderer) (float32, float32) {
	return 100, 30
}

func (*counterButton) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "counter", Flags: rasm.ClsInteractive}
}

func newCounterButton() *counterButton {
	b := &counterButton{}
	rasm.InitBase(b)

	return b
}

func (b *counterButton) Press(*input.Event) int {
	b.clicks++
	b.Invalidate()

	return 1
}

func TestBase_Add(t *testing.T) {
	t.Run("TreeInsertion", func(t *testing.T) {
		t.Run("TreeAddMoveRemove", func(t *testing.T) {
			root := column.New(column.Opt{}).BaseWidget()
			a, b, c := column.New(column.Opt{}), row.New(row.Opt{}), column.New(column.Opt{})

			require.True(t, root.Add(a))
			require.True(t, root.AddAt(b, 0)) // front
			require.Equal(t, 2, root.ChildCount())
			require.Equal(t, b, root.Child(0))
			require.Equal(t, a, root.Child(1))

			// a cycle is refused
			require.False(t, a.Add(root))
			require.False(t, root.Add(root))

			// move inside one parent: never detaches
			require.True(t, root.Move(b, 1))
			require.Equal(t, a, root.Child(0))
			require.Equal(t, b, root.Child(1))
			require.False(t, root.Move(c, 0)) // not a child

			// reparent: the child moves without being freed
			require.True(t, b.Add(c))
			require.True(t, root.Add(c))
			require.Equal(t, root, c.Parent)
			require.Zero(t, b.ChildCount())

			root.Remove(c)
			require.Nil(t, c.Parent)
			require.Equal(t, 2, root.ChildCount())
		})

		t.Run("TypedNilChild", func(t *testing.T) {
			var child *counterButton

			parent := column.New(column.Opt{}, child)
			require.Zero(t, parent.ChildCount())
			parent.Remove(child)
			require.False(t, parent.Move(child, 0))
		})
	})

	t.Run("Reparenting", func(t *testing.T) {
		root := column.New(column.Opt{})
		first := newCounterButton()
		second := newCounterButton()

		require.Equal(t, "counter", first.Type())
		require.Nil(t, first.Parent)
		require.Same(t, first, first.Widget)

		require.InDelta(t, float32(1), first.Weight, 0)
		require.True(t, first.Visible() && first.Enabled())
		require.Equal(t, 1, first.Press(nil))
		require.Equal(t, 1, first.clicks)

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		first.Weight = 2

		require.False(t, root.Add(&counterButton{}))
		require.True(t, root.Add(first))
		require.True(t, root.Add(second))
		require.Same(t, &first.Base, root.Kids[0])
		require.Same(t, first, root.Child(0))
		require.InDelta(t, float32(2), first.Weight, 0)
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
	t.Run("ReplaceDuringPress", func(t *testing.T) {
		ctx := rasm.NewContext(newDot())
		defer ctx.Free()

		r := gpu.NewRaster(300, 200)
		old := newCounterButton()
		ctx.SetHeader(old)

		_, drawErr := ctx.Render(r, 300, 200, true)
		require.NoError(t, drawErr)

		x, y := old.X+old.W/2, old.Y+old.H/2
		ctx.Press(x, y, 0)
		ctx.SetHeader(old)
		require.Same(t, &old.Base, ctx.Grab)

		ctx.SetHeader(newCounterButton())

		_, drawErr = ctx.Render(r, 300, 200, false)
		require.NoError(t, drawErr)
		ctx.Release(x, y, 0)
		require.Zero(t, old.releases)
		require.Nil(t, old.Ctx())
	})

	t.Run("RemoveFocusedHeader", func(t *testing.T) {
		ctx := rasm.NewContext(newDot())
		defer ctx.Free()

		field := textarea.New("draft", textarea.Opt{})
		ctx.SetHeader(field)

		_, drawErr := ctx.Render(gpu.NewRaster(300, 200), 300, 200, true)
		require.NoError(t, drawErr)
		ctx.FocusNode(field)
		require.Same(t, field.BaseWidget(), ctx.Focus)
		ctx.SetHeader(nil)
		require.Nil(t, ctx.Focus)
	})

	t.Run("ExclusiveMounts", func(t *testing.T) {
		child := newDot()
		root := column.New(column.Opt{}, child)
		a := rasm.NewContext(root)

		defer a.Free()

		b := rasm.NewContext(column.New(column.Opt{}))

		defer b.Free()

		header := newDot()
		a.SetHeader(header)
		b.SetHeader(child)
		require.Nil(t, b.Header())
		a.SetHeader(root)
		require.Same(t, &header.Base, a.Header())

		for _, mounted := range []rasm.Widget{root, header, child} {
			other := rasm.NewContext(mounted)
			require.Nil(t, other.Root)
			other.Free()
			require.Same(t, a, mounted.BaseWidget().Ctx())
		}

		require.False(t, b.Root.Add(root))
		require.False(t, b.Root.Add(header))
		b.Popups.Open(header, b.Root, nil)
		b.Popups.Open(newDot(), header, nil)
		b.BeginModal(root)
		require.Zero(t, b.Popups.Len())
		require.Nil(t, b.Modal)
		require.True(t, b.Root.Add(child))
		require.Same(t, b, child.Ctx())
	})

	t.Run("HeaderReplacement", func(t *testing.T) {
		root := column.New(column.Opt{}).BaseWidget()
		ctx := rasm.NewContext(root)
		header := column.New(column.Opt{}).BaseWidget()
		ctx.SetHeader(header)
		require.Equal(t, ctx, header.Ctx())
		require.True(t, ctx.LayoutDirty)

		other := column.New(column.Opt{}).BaseWidget()
		ctx.SetHeader(other)
		require.Nil(t, header.Ctx())
		require.Equal(t, ctx, other.Ctx())
		require.Equal(t, other, ctx.Header())
	})

	t.Run("RootAndHeaderOwnership", func(t *testing.T) {
		root := column.New(column.Opt{})
		header := column.New(column.Opt{})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.SetHeader(header)
		require.Same(t, ctx, root.Ctx())
		require.Same(t, ctx, header.BaseWidget().Ctx())
		require.Same(t, root.BaseWidget(), ctx.Root)
		require.Same(t, header.BaseWidget(), ctx.Header())
	})
}

func TestBase_Invalidate(t *testing.T) {
	t.Run("WidgetOperationsAcceptConcreteWidgets", func(t *testing.T) {
		root := column.New(column.Opt{})
		button := newCounterButton()
		require.True(t, root.Add(button))

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Configure(200, 100)
		ctx.Layout()

		button.Invalidate()

		ctx.LayoutDirty = false

		button.Relayout()
		require.True(t, ctx.LayoutDirty)

		textarea := textarea.New("", textarea.Opt{})
		require.True(t, root.Add(textarea))
		ctx.FocusNode(textarea)
		require.Same(t, textarea.BaseWidget(), ctx.Focus)
	})

	t.Run("InvalidateNilWidgetIsSafe", func(t *testing.T) {
		require.NotPanics(t, func() {
			(*rasm.Base)(nil).Invalidate()

			var button *counterButton

			rasm.BaseOf(button).Invalidate()
		})
	})
}

func rig() (*rasm.Context, *rasm.Base) {
	root := column.New(column.Opt{}).BaseWidget()
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func TestBase_Has(t *testing.T) {
	cases := []struct {
		name string
		new  func() *rasm.Base
		want rasm.Capability
	}{
		{"text", func() *rasm.Base { return text.New("", "", text.Opt{}).BaseWidget() }, rasm.CapTextInput},
		{"search", func() *rasm.Base { return search.New("", search.Opt{}).BaseWidget() }, rasm.CapTextInput},
		{
			"textarea",
			func() *rasm.Base { return textarea.New("", textarea.Opt{}).BaseWidget() },
			rasm.CapMultilineInput,
		},
		{
			"number",
			func() *rasm.Base { return number.New("", 0, number.Opt{}).BaseWidget() },
			rasm.CapTextInput | rasm.CapNoIme,
		},
		{
			"slider",
			func() *rasm.Base { return slider.New("", 0, slider.Opt{}).BaseWidget() },
			rasm.CapTabStop | rasm.CapNoIme,
		},
		{"hotkey", func() *rasm.Base { return hotkey.New("", "", hotkey.Opt{}).BaseWidget() }, rasm.CapNoIme},
		{
			"dropdown",
			func() *rasm.Base { return dropdown.New("", nil, "", dropdown.Opt{}).BaseWidget() },
			rasm.CapPopupOwner,
		},
		{"enum", func() *rasm.Base { return enum.New("", nil, "", enum.Opt{}).BaseWidget() }, rasm.CapPopupOwner},
		{
			"menubutton",
			func() *rasm.Base { return menubutton.New("", nil, menubutton.Opt{}).BaseWidget() },
			rasm.CapPopupOwner,
		},
		{"popover", func() *rasm.Base { return popover.New("", popover.Opt{}).BaseWidget() }, rasm.CapPopupOwner},
		{"canvas", func() *rasm.Base { return canvas.New(canvas.Opt{}).BaseWidget() }, rasm.CapCanvas},
		{"split", func() *rasm.Base { return split.New(nil, nil, split.Opt{}).BaseWidget() }, rasm.CapRow},
		{"column", func() *rasm.Base { return column.New(column.Opt{}).BaseWidget() }, rasm.CapColumn},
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

	txt.Edit = engine.NewEditor(txt.Text, false)
	require.NotNil(t, rasm.ImeCompOf(txt.BaseWidget()))

	num.Edit = engine.NewEditor("1", false)
	require.Nil(t, rasm.ImeCompOf(num.BaseWidget()))

	sl.Edit = engine.NewEditor("0", false)
	require.Nil(t, rasm.ImeCompOf(sl.BaseWidget()))

	hot := hotkey.New("", "", hotkey.Opt{})
	require.Nil(t, rasm.ImeCompOf(hot.BaseWidget()))
	require.NotNil(t, rasm.ImeCompOf(ta)) // the textarea's own composition
}

func TestEditNext(t *testing.T) {
	ctx, root := rig()
	a := text.New("", "", text.Opt{})

	a.Text = "one"
	root.Add(a)

	b := text.New("", "", text.Opt{})

	b.Text = "two"
	root.Add(b)

	a.BeginEdit(a, a.Text, true)
	require.Same(t, a, ctx.Focus.Widget)
	require.NotNil(t, a.Edit)

	rasm.EditNext(a, 1) // Tab: the next editable field activates
	require.Same(t, b, ctx.Focus.Widget)
	require.NotNil(t, b.Edit)

	require.Equal(t, 1, b.EditKey(&input.Event{Keysym: "Return"}))
	require.Nil(t, ctx.Focus)
	require.Nil(t, b.Edit)
}
