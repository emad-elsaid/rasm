// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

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

func TestMeter_Low(t *testing.T) {
	m := New(0, Opt{})
	require.True(t, m.HasMin)
	require.True(t, m.HasMax)
	require.InDelta(t, 0.0, m.Low(), 0)
	require.InDelta(t, 1.0, m.High(), 0)
	require.InDelta(t, 0.5, m.Optimum(), 0)
	require.InDelta(t, 0.0, m.Vmin, 0)
	require.InDelta(t, 1.0, m.Vmax, 0)
}

func TestMeter_High(t *testing.T) {
	m := New(0, Opt{})
	m.SetBounds(2, 0.5, 3)
	require.InDelta(t, 1, m.Low(), 0)
	require.InDelta(t, 1, m.High(), 0)
	m.SetMax(4)
	require.InDelta(t, 2, m.Low(), 0)
	require.InDelta(t, 2, m.High(), 0)
	require.InDelta(t, 3, m.Optimum(), 0)
	m.SetLow(0)

	require.InDelta(t, 0.5, m.High(), 0)
}

func TestMeterRegion(t *testing.T) {
	m := New(0, Opt{})
	other := New(0, Opt{})

	m.SetLow(0.2)
	require.InDelta(t, 0.0, other.Low(), 0)
	m.SetHigh(0.8)
	m.SetOptimum(1.5) // clamped to vmax=1
	require.InDelta(t, 1.0, m.Optimum(), 0)

	// middle is optimal: in [low, high] is 0, outside 1
	m.SetOptimum(0.5)

	m.Value = 0.5
	require.Equal(t, 0, meterRegion(m))

	m.Value = 0.1
	require.Equal(t, 1, meterRegion(m))

	// low region optimal: <= low 0, <= high 1, else 2
	m.SetOptimum(0.1)

	m.Value = 0.1
	require.Equal(t, 0, meterRegion(m))

	m.Value = 0.5
	require.Equal(t, 1, meterRegion(m))

	m.Value = 0.9
	require.Equal(t, 2, meterRegion(m))

	// high region optimal: >= high 0, >= low 1, else 2
	m.SetOptimum(0.9)

	m.Value = 0.8
	require.Equal(t, 0, meterRegion(m))

	m.Value = 0.2
	require.Equal(t, 1, meterRegion(m))

	m.Value = 0.1
	require.Equal(t, 2, meterRegion(m))
}

func TestMeter_Draw(t *testing.T) {
	r := drawRig(120, 20)
	m := New(0, Opt{})

	m.X, m.Y, m.W, m.H = 0, 0, 100, 20
	m.Value = 0.5
	m.Draw(testRD)

	fill := rasm.RGBA(testRD.ThemeSnapshot().Progress.Item)
	require.InDelta(t, fill[2], float64(pixelAtRow10(r, 10)&0xFF)/255, 0.02)

	track := rasm.RGBA(testRD.ThemeSnapshot().Progress.Inner)
	require.InDelta(t, track[2], float64(pixelAtRow10(r, 90)&0xFF)/255, 0.02)
}
