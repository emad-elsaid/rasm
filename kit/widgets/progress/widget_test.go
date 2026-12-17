// SPDX-License-Identifier: GPL-3.0-or-later

package progress

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

// drawRig points the shared test renderer at a fresh raster.
func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func pixelAtRow10(r *gpu.Raster, x int) uint32 {
	return r.Pixels()[10*r.Width()+x]
}

func TestProgressDrawsBar(t *testing.T) {
	r := drawRig(120, 20)
	p := New(0.5, Opt{})
	p.X, p.Y, p.W, p.H = 0, 0, 100, 20
	p.Draw(testRD)
	fill := kit.RGBA(testRD.ThemeSnapshot().Progress.Item)
	px := pixelAtRow10(r, 10)
	require.InDelta(t, fill[2], float64(px&0xFF)/255, 0.02, "the left half is the bar color")
	track := kit.RGBA(testRD.ThemeSnapshot().Progress.Inner)
	px = pixelAtRow10(r, 90)
	require.InDelta(t, track[2], float64(px&0xFF)/255, 0.02, "the right half is the track")
}
