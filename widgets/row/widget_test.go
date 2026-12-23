// SPDX-License-Identifier: GPL-3.0-or-later

package row

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestRow_Arrange(t *testing.T) {
	rd := rasm.NewRenderer()
	row := New(Opt{})
	a, b := label.New("A", label.Opt{}), label.New("B", label.Opt{})
	a.SetWeight(3)
	b.SetWeight(1)
	row.Add(a)

	row.Add(b)

	row.X, row.Y = 0, 0
	row.W, row.H = 400, 20
	row.Arrange(rd)

	// 3:1 over the width minus the gap, to integer rounding
	avail := 400 - 8
	require.InDelta(t, avail*3/4, a.W, 1)
	require.InDelta(t, avail/4, b.W, 1)
	require.Equal(t, a.X+a.W+8, b.X)
}

func TestNew(t *testing.T) {
	a := label.New("fixed", label.Opt{Fixed: true})
	b := label.New("wide", label.Opt{Weight: 2})
	c := label.New("narrow", label.Opt{Weight: 1})
	row := New(Opt{Spacing: new(5), Padding: 2}, a, b, c)
	require.Zero(t, a.Weight)
	require.InDelta(t, 2, b.Weight, 1e-6)
	require.InDelta(t, 1, c.Weight, 1e-6)

	ctx := rasm.NewContext(row)
	ctx.Configure(400, 120)
	require.Equal(t, 2, a.X)
	require.Equal(t, a.X+a.W+5, b.X)
	require.Equal(t, b.X+b.W+5, c.X)
	require.LessOrEqual(t, core.AbsInt(b.W-2*c.W), 1)
	require.InDelta(t, 400-2*2-a.W-2*5, b.W+c.W, 1)
}
