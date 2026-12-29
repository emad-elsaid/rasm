// SPDX-License-Identifier: GPL-3.0-or-later

package grid

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestGrid_LayoutWidget(t *testing.T) {
	t.Run("unbounded width uses the widest cell", func(t *testing.T) {
		rd := rasm.NewRenderer()
		g := rasm.Init(&Grid{Content: []rasm.Widget{&text.Text{String: "a"}, &text.Text{String: "long"}}})
		g.SetSpacing(flex.NoGap)

		w, h := rasm.Layout(g, rd, rasm.Constraints{MaxWidth: rasm.Unbounded, MaxHeight: rasm.Unbounded})
		require.InDelta(t, 2*rd.TextWidth("long", false), w, 0.001)
		require.InDelta(t, rd.LineHeight(), h, 0.001)
	})

	t.Run("reset columns on redraw", func(t *testing.T) {
		rd := rasm.NewRenderer()
		g := rasm.Init(&Grid{Columns: 1, Content: []rasm.Widget{&text.Text{String: "a"}, &text.Text{String: "b"}}})
		_, h := rasm.Natural(g, rd)
		rasm.Arrange(g, 0, 0, 100, h, rd)
		require.Greater(t, g.ChildBase(1).Y, g.ChildBase(0).Y)

		g.Columns = 0
		g.Redraw()

		_, reset := rasm.Natural(g, rd)
		require.Less(t, reset, h)
		rasm.Arrange(g, 0, 0, 100, h, rd)
		require.Equal(t, g.ChildBase(0).Y, g.ChildBase(1).Y)
		require.Greater(t, g.ChildBase(1).X, g.ChildBase(0).X)
	})

	t.Run("Scaled defaults and pixel overrides", func(t *testing.T) {
		rd := rasm.NewRenderer()
		g := rasm.Init(
			&Grid{Content: []rasm.Widget{rasm.Init(&text.Text{String: "a"}), rasm.Init(&text.Text{String: "b"})}},
		)
		g.SetPaddingUnits(0.25)
		g.SetSpacingUnits(0.125)

		rd.ViewScale = 1.25

		w, h := rasm.Natural(g, rd)
		rasm.Arrange(g, 0, 0, w, h, rd)

		a, b := g.ChildBase(0), g.ChildBase(1)
		require.InDelta(t, rd.LayoutUnit()/4, w-b.LayoutRect.Xmax, 0.0001)
		require.InDelta(t, rd.LayoutUnit()/4, h-a.LayoutRect.Ymax, 0.0001)
		require.InDelta(t, rd.LayoutUnit()/8, b.LayoutRect.Xmin-a.LayoutRect.Xmax, 0.0001)

		g.SetPadding(2)
		g.SetSpacingUnits(0)
		rasm.Arrange(g, 0, 0, w, h, rd)
		require.Equal(t, 2, a.X)
		require.Equal(t, a.X+a.W, b.X)
	})

	t.Run("Adjacent columns share half-pixel boundaries", func(t *testing.T) {
		g := rasm.Init(&Grid{Columns: 12})
		g.SetSpacing(flex.NoGap)

		for range 12 {
			g.Add(rasm.Init(&text.Text{String: "x"}))
		}

		rasm.Arrange(g, 0, 0, 103, 30, rasm.NewRenderer())

		right := 0
		for _, c := range g.ChildBases() {
			require.Equal(t, right, c.X)

			right += c.W
		}

		require.Equal(t, 103, right)
	})

	t.Run("Last column reaches the parent edge", func(t *testing.T) {
		g := rasm.Init(&Grid{Columns: 7})
		g.SetSpacing(flex.NoGap)

		for range 7 {
			g.Add(rasm.Init(&text.Text{String: "x"}))
		}

		rasm.Arrange(g, 0, 0, 113.5, 30, rasm.NewRenderer())
		require.Equal(t, g.W, g.ChildBase(6).X+g.ChildBase(6).W)
	})

	rd := rasm.NewRenderer()
	g := rasm.Init(&Grid{}) // init sets columns 2
	require.Equal(t, 2, g.Columns)

	a, b, c := &text.Text{String: "a"}, &text.Text{String: "b"}, &text.Text{String: "c"}
	g.Add(a)
	g.Add(b)
	g.Add(c)

	rasm.Arrange(g, 0, 0, 100, 90, rd)
	require.Equal(t, 0, a.X)
	require.Equal(t, 54, b.X) // cw 46 + gap 8
	require.Equal(t, 0, c.X)  // second row
	require.Greater(t, c.Y, a.Y)
}
