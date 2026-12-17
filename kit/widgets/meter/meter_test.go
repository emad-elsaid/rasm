// Tests for the meter gauge.
// SPDX-License-Identifier: GPL-3.0-or-later
package meter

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

func TestMeterRangeDefaults(t *testing.T) {
	m := NewMeter().BaseWidget()
	require.NotNil(t, m)
	lo, _ := MeterGetNum(m, "low")
	hi, _ := MeterGetNum(m, "high")
	opt, _ := MeterGetNum(m, "optimum")
	require.InDelta(t, 0.0, lo, 0)
	require.InDelta(t, 1.0, hi, 0)
	require.InDelta(t, 0.5, opt, 0)
	require.InDelta(t, 0.0, m.Vmin, 0)
	require.InDelta(t, 1.0, m.Vmax, 0)
}

func TestMeterClampsAndRegions(t *testing.T) {
	m := NewMeter().BaseWidget()
	other := NewMeter().BaseWidget()
	require.True(t, MeterSetNum(m, "low", 0.2))
	otherLow, _ := MeterGetNum(other, "low")
	require.InDelta(t, 0.0, otherLow, 0)
	require.True(t, MeterSetNum(m, "high", 0.8))
	require.True(t, MeterSetNum(m, "optimum", 1.5)) // clamped to vmax=1
	opt, _ := MeterGetNum(m, "optimum")
	require.InDelta(t, 1.0, opt, 0)

	// middle is optimal: in [low, high] is 0, outside 1
	require.True(t, MeterSetNum(m, "optimum", 0.5))
	m.Value = 0.5
	require.Equal(t, 0, meterRegion(m))
	m.Value = 0.1
	require.Equal(t, 1, meterRegion(m))

	// low region optimal: <= low 0, <= high 1, else 2
	require.True(t, MeterSetNum(m, "optimum", 0.1))
	m.Value = 0.1
	require.Equal(t, 0, meterRegion(m))
	m.Value = 0.5
	require.Equal(t, 1, meterRegion(m))
	m.Value = 0.9
	require.Equal(t, 2, meterRegion(m))

	// high region optimal: >= high 0, >= low 1, else 2
	require.True(t, MeterSetNum(m, "optimum", 0.9))
	m.Value = 0.8
	require.Equal(t, 0, meterRegion(m))
	m.Value = 0.2
	require.Equal(t, 1, meterRegion(m))
	m.Value = 0.1
	require.Equal(t, 2, meterRegion(m))
}

func TestMeterDrawsProgress(t *testing.T) {
	r := drawRig(120, 20)
	m := NewMeter().BaseWidget()
	m.X, m.Y, m.W, m.H = 0, 0, 100, 20
	m.Value = 0.5
	m.Widget.(kit.Drawer).Draw(testRD)
	fill := kit.RGBA(testRD.ThemeSnapshot().Progress.Item)
	require.InDelta(t, fill[2], float64(pixelAtRow10(r, 10)&0xFF)/255, 0.02)
	track := kit.RGBA(testRD.ThemeSnapshot().Progress.Inner)
	require.InDelta(t, track[2], float64(pixelAtRow10(r, 90)&0xFF)/255, 0.02)
}
