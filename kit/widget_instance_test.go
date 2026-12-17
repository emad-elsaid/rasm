// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

type counterButton struct {
	kit.Base
	clicks int
}

func (*counterButton) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "counter", Flags: kit.ClsInteractive}
}

func newCounterButton() *counterButton {
	b := &counterButton{}
	b.Base = *kit.InitBase(b)

	return b
}

func (b *counterButton) Press(*kit.InputEvent) int {
	b.clicks++
	b.Invalidate()

	return 1
}

func TestWidgetInstanceOwnsInputAcrossReparenting(t *testing.T) {
	root := kit.NewColumn()
	first := newCounterButton()
	second := newCounterButton()
	require.Equal(t, "counter", first.Type())
	require.Nil(t, first.Parent)
	require.Same(t, first, first.Widget)
	require.Equal(t, float32(1), first.Weight)
	require.Equal(t, kit.NFVisible|kit.NFEnabled|kit.NFEmboss|kit.NFArrange, first.Flags)
	require.Equal(t, 1, first.Press(nil))
	require.Equal(t, 1, first.clicks)

	ctx := kit.NewContext(root)
	defer ctx.Free()
	first.Weight = 2
	require.False(t, root.Add(&counterButton{}))
	require.True(t, root.Add(first))
	require.True(t, root.Add(second))
	require.Same(t, &first.Base, root.Child(0))
	require.Same(t, first, root.Child(0).Widget)
	require.Equal(t, float32(2), first.Weight)
	ctx.Configure(200, 100)
	ctx.Layout()
	require.Equal(t, 1, ctx.Press(first.X+1, first.Y+1, 0))
	ctx.Release(first.X+1, first.Y+1, 0)
	require.Equal(t, 2, first.clicks)
	require.Zero(t, second.clicks)

	row := kit.NewRow()
	require.True(t, root.Add(row))
	require.True(t, row.Add(first))
	require.Same(t, row.BaseWidget(), first.Parent)
	require.Same(t, row, first.Parent.Widget)
	require.Same(t, &first.Base, row.Child(0))
	require.Equal(t, 2, first.clicks)
}

func TestTypedRootAndHeaderOwnTheirBase(t *testing.T) {
	root := kit.NewColumn()
	header := kit.NewColumn()
	ctx := kit.NewContext(root)
	defer ctx.Free()

	ctx.SetHeader(header)
	require.Same(t, ctx, root.CtxRoot)
	require.Same(t, ctx, header.BaseWidget().CtxRoot)
	require.Same(t, root.BaseWidget(), ctx.Root)
	require.Same(t, header.BaseWidget(), ctx.Header)
}

func TestWidgetOperationsAcceptConcreteWidgets(t *testing.T) {
	root := kit.NewColumn()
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

	textarea := text.NewTextarea()
	require.True(t, root.Add(textarea))
	ctx.FocusNode(textarea)
	require.Same(t, textarea.BaseWidget(), ctx.Focus)
}

func TestInvalidateNilWidgetIsSafe(t *testing.T) {
	require.NotPanics(t, func() {
		kit.Invalidate(nil)
		var button *counterButton
		kit.Invalidate(button)
	})
}
