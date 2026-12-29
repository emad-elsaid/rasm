// SPDX-License-Identifier: GPL-3.0-or-later

package row

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestRow_Init(t *testing.T) {
	t.Run("NestedFractionalWidths", func(t *testing.T) {
		rd := rasm.NewRenderer()
		a, b, c := &Row{}, &Row{}, &Row{}
		inner := rasm.Init(&Row{Spacing: flex.NoGap, Content: []rasm.Widget{rasm.Init(a), rasm.Init(b)}})
		outer := rasm.Init(&Row{Spacing: flex.NoGap, Content: []rasm.Widget{inner, rasm.Init(c)}})

		rasm.Arrange(outer, 0.125, 0.25, 101.25, 20.5, rd)
		require.Equal(t, rasm.R(0.125, 0.25, 25.3125, 20.5), a.LayoutRect)
		require.InDelta(t, a.LayoutRect.Xmax, b.LayoutRect.Xmin, 0)
		require.InDelta(t, b.LayoutRect.Xmax, c.LayoutRect.Xmin, 0)
		require.Equal(t, 25, b.X)
		require.Equal(t, b.X+b.W, c.X)
	})

	t.Run("DynamicShare", func(t *testing.T) {
		rd := rasm.NewRenderer()
		row := rasm.Init(&Row{})
		a, b := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})

		row.Add(a)
		row.Add(b)
		row.SetItem(a, flex.Portion(3))

		rasm.Arrange(row, 0, 0, 400, 20, rd)

		// 3:1 over the width minus the gap, to integer rounding
		avail := 400 - 8
		require.InDelta(t, avail*3/4, a.W, 1)
		require.InDelta(t, avail/4, b.W, 1)
		require.Equal(t, a.X+a.W+8, b.X)
	})
	t.Run("ShareAnimation", func(t *testing.T) {
		a, b := rasm.Init(&Row{}), rasm.Init(&Row{})
		group := rasm.Init(&Row{Spacing: flex.NoGap, Items: []flex.Item{flex.Portion(2)}, Content: []rasm.Widget{a, b}})
		item := group.Item(b)

		item.Shrink = 1
		group.SetItem(b, item)
		group.AnimateGrow(a, anim.New[float32]().To(3).Duration(0))
		rasm.Arrange(group, 0, 0, 100, 20, rasm.NewRenderer())
		require.Equal(t, 75, a.W)
		require.Equal(t, 25, b.W)
	})
	t.Run("Shares", func(t *testing.T) {
		a := rasm.Init(&text.Text{String: "fixed"})
		b := rasm.Init(&text.Text{String: "wide"})
		c := rasm.Init(&text.Text{String: "narrow"})
		row := rasm.Init(&Row{
			Items:   []flex.Item{{}, flex.Portion(2), flex.Portion(1)},
			Spacing: 5,
			Padding: 2,
			Content: []rasm.Widget{a, b, c},
		})
		require.Zero(t, row.Item(a).Grow)
		require.InDelta(t, 2, row.Item(b).Grow, 1e-6)
		require.InDelta(t, 1, row.Item(c).Grow, 1e-6)

		ctx := rasm.NewContext(row)
		ctx.Configure(400, 120)
		require.Equal(t, 2, a.X)
		require.Equal(t, a.X+a.W+5, b.X)
		require.Equal(t, b.X+b.W+5, c.X)
		require.LessOrEqual(t, scalar.AbsInt(b.W-2*c.W), 1)
		require.InDelta(t, 400-2*2-a.W-2*5, b.W+c.W, 1)
	})
}

func TestRow_InitFixed(t *testing.T) {
	a, b := &text.Text{String: "A"}, &text.Text{String: "B"}
	child := func(i int) rasm.Widget { return [...]rasm.Widget{a, b}[i] }
	w := &Row{Spacing: flex.NoGap}
	w.InitFixed(2, child)
	w.InitFixed(2, child)
	require.Panics(t, func() { w.InitFixed(2, func(int) rasm.Widget { return b }) })

	rasm.Arrange(w, 0, 0, 100, 20, rasm.NewRenderer())
	require.Equal(t, 50, a.W)
	require.Equal(t, 50, b.X)
	require.Equal(t, 2, w.Base.ChildCount())
	require.Same(t, a, w.Base.Child(0))
	require.Same(t, b, w.Child(1))
	require.Nil(t, w.Child(-1))
	require.Nil(t, w.Child(2))

	require.False(t, w.Add(&text.Text{}))
	require.False(t, w.Move(a, 1))
	w.Remove(a)
	a.Free()
	require.Same(t, w, a.ParentWidget())

	other := rasm.Init(&Row{})

	require.Panics(t, func() { other.InitFixed(2, child) })
	require.False(t, other.Add(a))
	require.True(t, other.Add(&text.Text{}))
	require.Equal(t, 1, other.ChildCount())

	empty := &Row{}
	empty.InitFixed(0, child)
	require.False(t, empty.Add(&text.Text{}))
}
