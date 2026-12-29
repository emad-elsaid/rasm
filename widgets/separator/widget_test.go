// SPDX-License-Identifier: GPL-3.0-or-later

package separator

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestSeparator_SetLine(t *testing.T) {
	rd := rasm.NewRenderer()
	r := gpu.NewRaster(40, 20)
	rd.BeginFrame(r, 40, 20)

	sep := rasm.Init(&Separator{})

	layoutRD := rasm.RendererOf(sep)
	rasm.Layout(sep, layoutRD, rasm.Tight(40, 8)).At(layoutRD, 0, 0)
	rasm.DrawTree(sep, rd)
	require.Zero(t, pxAt(r, 20, 4))
	sep.SetLine(true)
	rasm.DrawTree(sep, rd)

	require.NotZero(t, pxAt(r, 20, 4)) // the faint line
}

func pxAt(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
