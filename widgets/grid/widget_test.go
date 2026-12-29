// SPDX-License-Identifier: GPL-3.0-or-later

package grid

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestGrid_Layout(t *testing.T) {
	t.Run("unbounded width uses the widest cell", func(t *testing.T) {
		rd := rasm.NewRenderer()
		g := rasm.Init(&Grid{Content: []rasm.Widget{&text.Text{String: "a"}, &text.Text{String: "long"}}})
		g.SetSpacing(flex.NoGap)

		w, h := rasm.Layout(g, rd, rasm.Constraints{MaxWidth: rasm.Unbounded, MaxHeight: rasm.Unbounded}).Size()
		require.InDelta(t, 2*rd.TextWidth("long", false), w, 0.001)
		require.InDelta(t, rd.LineHeight(), h, 0.001)
	})

	t.Run("reset columns on redraw", func(t *testing.T) {
		rd := rasm.NewRenderer()
		g := rasm.Init(&Grid{Columns: 1, Content: []rasm.Widget{&text.Text{String: "a"}, &text.Text{String: "b"}}})
		_, h := rasm.Layout(g, rd, rasm.Loose(0)).Preferred()
		rasm.Layout(g, rd, rasm.Tight(100, h)).At(rd, 0, 0)
		require.Greater(t, g.ChildBase(1).Box().Y, g.ChildBase(0).Box().Y)

		g.Columns = 0
		g.Redraw()

		_, reset := rasm.Layout(g, rd, rasm.Loose(0)).Preferred()
		require.Less(t, reset, h)
		rasm.Layout(g, rd, rasm.Tight(100, h)).At(rd, 0, 0)
		require.Equal(t, g.ChildBase(0).Box().Y, g.ChildBase(1).Box().Y)
		require.Greater(t, g.ChildBase(1).Box().X, g.ChildBase(0).Box().X)
	})

	t.Run("Scaled defaults and pixel overrides", func(t *testing.T) {
		rd := rasm.NewRenderer()
		g := rasm.Init(
			&Grid{Content: []rasm.Widget{rasm.Init(&text.Text{String: "a"}), rasm.Init(&text.Text{String: "b"})}},
		)
		g.SetPaddingUnits(0.25)
		g.SetSpacingUnits(0.125)

		rd.ViewScale = 1.25

		w, h := rasm.Layout(g, rd, rasm.Loose(0)).Preferred()
		rasm.Layout(g, rd, rasm.Tight(w, h)).At(rd, 0, 0)

		a, b := g.ChildBase(0), g.ChildBase(1)
		require.InDelta(t, rd.LayoutUnit()/4, w-b.Box().LayoutRect.Xmax, 0.0001)
		require.InDelta(t, rd.LayoutUnit()/4, h-a.Box().LayoutRect.Ymax, 0.0001)
		require.InDelta(t, rd.LayoutUnit()/8, b.Box().LayoutRect.Xmin-a.Box().LayoutRect.Xmax, 0.0001)

		g.SetPadding(2)
		g.SetSpacingUnits(0)
		rasm.Layout(g, rd, rasm.Tight(w, h)).At(rd, 0, 0)
		require.Equal(t, 2, a.Box().X)
		require.Equal(t, a.Box().X+a.Box().W, b.Box().X)
	})

	t.Run("Adjacent columns share half-pixel boundaries", func(t *testing.T) {
		g := rasm.Init(&Grid{Columns: 12})
		g.SetSpacing(flex.NoGap)

		for range 12 {
			g.Add(rasm.Init(&text.Text{String: "x"}))
		}

		rd := rasm.NewRenderer()
		rasm.Layout(g, rd, rasm.Tight(103, 30)).At(rd, 0, 0)

		right := 0
		for _, c := range g.ChildBases() {
			require.Equal(t, right, c.Box().X)

			right += c.Box().W
		}

		require.Equal(t, 103, right)
	})

	t.Run("Last column reaches the parent edge", func(t *testing.T) {
		g := rasm.Init(&Grid{Columns: 7})
		g.SetSpacing(flex.NoGap)

		for range 7 {
			g.Add(rasm.Init(&text.Text{String: "x"}))
		}

		rd := rasm.NewRenderer()
		rasm.Layout(g, rd, rasm.Tight(113.5, 30)).At(rd, 0, 0)
		require.Equal(t, g.Box().W, g.ChildBase(6).Box().X+g.ChildBase(6).Box().W)
	})

	rd := rasm.NewRenderer()
	g := rasm.Init(&Grid{}) // init sets columns 2
	require.Equal(t, 2, g.Columns)

	a, b, c := &text.Text{String: "a"}, &text.Text{String: "b"}, &text.Text{String: "c"}
	g.Add(a)
	g.Add(b)
	g.Add(c)

	rasm.Layout(g, rd, rasm.Tight(100, 90)).At(rd, 0, 0)
	require.Equal(t, 0, a.Box().X)
	require.Equal(t, 54, b.Box().X) // cw 46 + gap 8
	require.Equal(t, 0, c.Box().X)  // second row
	require.Greater(t, c.Box().Y, a.Box().Y)
}
