// SPDX-License-Identifier: GPL-3.0-or-later

package grid

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestGrid_Arrange(t *testing.T) {
	rd := kit.NewRenderer()
	g := New(Opt{}) // init sets columns 2
	require.Equal(t, 2, g.Columns)
	a, b, c := label.New("a", label.Opt{}), label.New("b", label.Opt{}), label.New("c", label.Opt{})
	g.Add(a)
	g.Add(b)
	g.Add(c)
	g.X, g.Y = 0, 0
	g.W, g.H = 100, 90
	g.Arrange(rd)
	require.Equal(t, 0, a.X)
	require.Equal(t, 54, b.X) // cw 46 + gap 8
	require.Equal(t, 0, c.X)  // second row
	require.Greater(t, c.Y, a.Y)
}
