// SPDX-License-Identifier: GPL-3.0-or-later

package grid

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestGrid_Arrange(t *testing.T) {
	t.Run("Adjacent columns share half-pixel boundaries", func(t *testing.T) {
		g := New(Opt{Columns: new(12)})
		g.SetSpacing(0)

		for range 12 {
			g.Add(label.New("x", label.Opt{}))
		}

		rasm.Arrange(g, 0, 0, 103, 30, rasm.NewRenderer())

		right := 0
		for _, c := range g.Kids {
			require.Equal(t, right, c.X)

			right += c.W
		}

		require.Equal(t, 103, right)
	})

	t.Run("Last column reaches the parent edge", func(t *testing.T) {
		g := New(Opt{Columns: new(7)})
		g.SetSpacing(0)

		for range 7 {
			g.Add(label.New("x", label.Opt{}))
		}

		rasm.Arrange(g, 0, 0, 113.5, 30, rasm.NewRenderer())
		require.Equal(t, g.W, g.Kids[6].X+g.Kids[6].W)
	})

	rd := rasm.NewRenderer()
	g := New(Opt{}) // init sets columns 2
	require.Equal(t, 2, g.Columns)

	a, b, c := label.New("a", label.Opt{}), label.New("b", label.Opt{}), label.New("c", label.Opt{})
	g.Add(a)
	g.Add(b)

	g.Add(c)

	rasm.Arrange(g, 0, 0, 100, 90, rd)
	require.Equal(t, 0, a.X)
	require.Equal(t, 54, b.X) // cw 46 + gap 8
	require.Equal(t, 0, c.X)  // second row
	require.Greater(t, c.Y, a.Y)
}
