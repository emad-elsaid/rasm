// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestMeter_Low(t *testing.T) {
	m := rasm.Init(&Meter{})
	require.True(t, m.HasMin)
	require.True(t, m.HasMax)
	require.InDelta(t, 0.0, m.Low(), 0)
	require.InDelta(t, 1.0, m.High(), 0)
	require.InDelta(t, 0.5, m.Optimum(), 0)
	require.InDelta(t, 0.0, m.Vmin, 0)
	require.InDelta(t, 1.0, m.Vmax, 0)
}

func TestMeter_High(t *testing.T) {
	m := rasm.Init(&Meter{})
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
	m := rasm.Init(&Meter{})
	other := rasm.Init(&Meter{})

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
	t.Run("range changes repaint the fill", func(t *testing.T) {
		m := rasm.Init(&Meter{Value: 0.5})
		ctx := rasm.NewContext(m)

		defer ctx.Free()

		ctx.SetAnimations(false)

		r := gpu.NewRaster(100, 20)
		_, err := ctx.Render(r, 100, 20, true)
		require.NoError(t, err)
		require.False(t, ctx.NeedsRender())

		for _, change := range []func(){
			func() { m.SetMax(2) },
			func() { m.SetMin(-1) },
		} {
			before := pixelAtRow10(r, 40)

			change()
			require.True(t, ctx.NeedsRender())

			regions, err := ctx.Render(r, 100, 20, false)
			require.NoError(t, err)
			require.Positive(t, regions)
			require.NotEqual(t, before, pixelAtRow10(r, 40))
		}
	})

	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 120, 20)
	m := rasm.Init(&Meter{})

	layoutRD := rasm.RendererOf(m)
	rasm.Layout(m, layoutRD, rasm.Tight(100, 20)).At(layoutRD, 0, 0)

	m.Value = 0.5
	rd.Bounds = m.Box()
	m.Draw(rd)

	fill := colors.RGBA(rd.ThemeSnapshot().Progress.Item)
	require.InDelta(t, fill[2], float64(pixelAtRow10(r, 10)&0xFF)/255, 0.02)

	track := colors.RGBA(rd.ThemeSnapshot().Progress.Inner)
	require.InDelta(t, track[2], float64(pixelAtRow10(r, 90)&0xFF)/255, 0.02)

	t.Run("thresholds change only the fill", func(t *testing.T) {
		m.SetValueSilent(0.1)
		m.SetBounds(0.2, 0.8, 0.1)

		rd.Bounds = m.Box()
		m.Draw(rd)

		best, background := pixelAtRow10(r, 5), pixelAtRow10(r, 90)

		m.SetOptimum(0.5)

		rd.Bounds = m.Box()
		m.Draw(rd)

		warning := pixelAtRow10(r, 5)
		require.NotEqual(t, best, warning)

		m.SetOptimum(0.9)

		rd.Bounds = m.Box()
		m.Draw(rd)

		worst := pixelAtRow10(r, 5)
		require.NotEqual(t, best, worst)
		require.NotEqual(t, warning, worst)
		require.Equal(t, background, pixelAtRow10(r, 90))
	})
}

func pixelAtRow10(r *gpu.Raster, x int) uint32 {
	return r.Pixels()[10*r.Width()+x]
}
