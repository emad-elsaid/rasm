// SPDX-License-Identifier: GPL-3.0-or-later

package row

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestRowLayoutWeights(t *testing.T) {
	rd := kit.NewRenderer()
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
