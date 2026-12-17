// SPDX-License-Identifier: GPL-3.0-or-later

package separator

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestSeparatorLineFlag(t *testing.T) {
	rd := kit.NewRenderer()
	r := gpu.NewRaster(40, 20)
	rd.BeginFrame(r, 40, 20)
	sep := New(Opt{})
	sep.X, sep.Y, sep.W, sep.H = 0, 0, 40, 8
	kit.DrawTree(sep, rd)
	require.Zero(t, pxAt(r, 20, 4)) // no NF_LINE: nothing
	sep.SetLine(true)
	kit.DrawTree(sep, rd)
	require.NotZero(t, pxAt(r, 20, 4)) // the faint line
}

func pxAt(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
