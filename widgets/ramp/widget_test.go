// SPDX-License-Identifier: GPL-3.0-or-later

package ramp

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestEvaluate(t *testing.T) {
	ramp := rasm.Init(&Ramp{})
	require.NotNil(t, ramp)
	require.Equal(t, "ramp", ramp.Type())
	require.Equal(t, 2, ramp.Count())
	require.Equal(t, 0, ramp.Active())

	pos, c, ok := Get(ramp, 0)
	require.True(t, ok)
	require.InDelta(t, 0, pos, 0)
	require.Equal(t, colors.Color{0, 0, 0, 1}, c)

	pos, c, ok = Get(ramp, 1)
	require.True(t, ok)
	require.InDelta(t, 1, pos, 0)
	require.Equal(t, colors.Color{1, 1, 1, 1}, c)

	_, _, ok = Get(ramp, -1)
	require.False(t, ok)

	_, _, ok = Get(ramp, ramp.Count())
	require.False(t, ok)

	out := Evaluate(ramp, 0)
	require.Equal(t, colors.Color{0, 0, 0, 1}, out)

	out = Evaluate(ramp, 0.5)
	require.InDelta(t, 0.5, out[0], 1e-6)
	require.InDelta(t, 0.5, out[1], 1e-6)

	out = Evaluate(ramp, 1)
	require.Equal(t, colors.Color{1, 1, 1, 1}, out)

	// before the first and after the last stop: clamped
	out = Evaluate(ramp, -2)
	require.Equal(t, colors.Color{0, 0, 0, 1}, out)

	out = Evaluate(ramp, 3)
	require.Equal(t, colors.Color{1, 1, 1, 1}, out)

	// ease (smoothstep): x=0.25 -> 0.15625
	ramp.SetInterpolation(interpEase)

	out = Evaluate(ramp, 0.25)
	require.InDelta(t, 0.15625, out[0], 1e-6)
	// constant: the left stop until the right one is reached
	ramp.SetInterpolation(interpConstant)

	out = Evaluate(ramp, 0.99)
	require.Equal(t, colors.Color{0, 0, 0, 1}, out)

	out = Evaluate(ramp, 1)
	require.Equal(t, colors.Color{0, 0, 0, 1}, out)

	out = Evaluate(ramp, 1.01)
	require.Equal(t, colors.Color{1, 1, 1, 1}, out)
	require.Equal(t, interpConstant, ramp.Interpolation())
}

func TestGet(t *testing.T) {
	ramp := rasm.Init(&Ramp{})
	pos := []float32{0.8, 0, 0.4}
	cols := []colors.Color{
		{1, 0, 0, 1}, {0, 0, 0, 1}, {1, 1, 1, 1},
	}
	Set(ramp, pos, cols, 3)
	require.Equal(t, 3, ramp.Count())
	require.Equal(t, 0, ramp.Active())

	// stored order is untouched; evaluation sorts
	p, c, _ := Get(ramp, 0)
	require.InDelta(t, 0.8, p, 1e-6)
	require.Equal(t, colors.Color{1, 0, 0, 1}, c)

	out := Evaluate(ramp, 0.2) // black -> white at 0.4, halfway
	require.InDelta(t, 0.5, out[0], 1e-6)

	out = Evaluate(ramp, 0.6) // white -> red at 0.8, halfway
	require.InDelta(t, 1, out[0], 1e-6)
	require.InDelta(t, 0.5, out[1], 1e-6)

	// the active stop's color, clamped nowhere by the API
	ramp.SetActiveColor(colors.Color{0, 1, 0, 0.5})

	_, c, _ = Get(ramp, 0)
	require.Equal(t, colors.Color{0, 1, 0, 0.5}, c)

	ramp.SetActive(2)
	require.Equal(t, 2, ramp.Active())
	ramp.SetActivePos(0.25)

	p, _, _ = Get(ramp, 2)
	require.InDelta(t, 0.25, p, 1e-6)
	ramp.SetActivePos(2)

	p, _, _ = Get(ramp, 2)
	require.InDelta(t, 1, p, 1e-6)
	ramp.AddStopAt(0.5)

	require.Equal(t, 4, ramp.Count())
	require.Equal(t, 3, ramp.Active())

	checkRampRemoval(t, ramp)
}

func TestRamp_Count(t *testing.T) {
	ramp := rasm.Init(&Ramp{})

	rd := rasm.RendererOf(ramp)
	rasm.Layout(ramp, rd, rasm.Tight(201, 60)).At(rd, 10, 20)

	// input.Ctrl+click adds a stop at the pointer and starts dragging it
	require.Equal(t, 1, ramp.Press(&input.Event{X: 110, Mods: input.Ctrl}))
	require.Equal(t, 3, ramp.Count())
	require.Equal(t, 2, ramp.Active())

	p, c, _ := Get(ramp, 2)
	require.InDelta(t, 0.5, p, 1e-6)
	require.InDelta(t, 0.5, c[0], 1e-6)

	// the pointer drags it; input.Ctrl snaps to tenths
	require.Equal(t, 1, ramp.Drag(&input.Event{X: 160, Mods: input.Ctrl}))

	p, _, _ = Get(ramp, 2)
	require.InDelta(t, 0.8, p, 1e-6)
	require.Equal(t, 1, ramp.Release(&input.Event{}))
	require.Equal(t, -1, ramp.data.drag)

	// plain press selects the nearest stop and starts a drag
	require.Equal(t, 1, ramp.Press(&input.Event{X: 12}))
	require.Equal(t, 0, ramp.Active())
	require.Equal(t, 0, ramp.data.drag)

	// Delete removes the active stop
	require.Equal(t, 1, ramp.Key(&input.Event{Keysym: "Delete"}))
	require.Equal(t, 2, ramp.Count())
	// input.Ctrl+Delete is not a removal
	require.Zero(t, ramp.Key(&input.Event{Keysym: "Delete", Mods: input.Ctrl}))
	require.Equal(t, 2, ramp.Count())
}

func TestRamp_Press(t *testing.T) {
	t.Run("insert past 32 stops", func(t *testing.T) {
		r := rasm.Init(&Ramp{})
		pos := make([]float32, 32)
		cols := make([]colors.Color, 32)

		for i := range pos {
			pos[i] = float32(i) / 31
			cols[i][0] = pos[i]
		}

		Set(r, pos, cols, len(pos))

		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{r}}), 320, 100)

		defer s.Close()

		s.Frame()
		s.Click(r.Box().X+r.Box().W/2, r.Box().Y+5, input.Ctrl)
		s.Frame()
		require.Equal(t, 32, r.Active())

		p, color, ok := Get(r, 32)
		require.True(t, ok)
		require.InDelta(t, 0.5, p, 0.01)
		require.InDelta(t, p, color[0], 1e-6)
		r.RemoveActive()

		require.Equal(t, 32, r.Count())
	})

	t.Run("drag new stop away from endpoint", func(t *testing.T) {
		ramp := rasm.Init(&Ramp{})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{ramp}}), 320, 100)

		defer s.Close()

		s.Frame()

		x, y := ramp.Box().X+ramp.Box().W-1, ramp.Box().Y+5
		s.Click(x, y, input.Ctrl)
		s.Press(x, y, 0)
		s.Motion(x-10, y, 0)
		s.Motion(x-1, y, 0)
		s.Release(x-1, y, 0)
		require.Equal(t, 2, ramp.Active())

		pos, _, _ := Get(ramp, 1)

		require.InDelta(t, float32(1), pos, 0)

		moved, _, _ := Get(ramp, 2)
		require.InDelta(t, 1-1/float64(ramp.Box().W-1), moved, 1e-6)
	})

	for _, edge := range []string{"left", "right"} {
		t.Run(edge, func(t *testing.T) {
			ramp := rasm.Init(&Ramp{})
			s := coretest.New(rasm.Init(&column.Column{Padding: 16, Content: []rasm.Widget{ramp}}), 320, 100)

			defer s.Close()

			s.Frame()

			x, step, stop := ramp.Box().X, 1, 0
			if edge == "right" {
				x, step, stop = ramp.Box().X+ramp.Box().W-1, -1, 1
			}

			y := ramp.Box().Y + 5
			s.Click(x+step, y, input.Ctrl)

			pos, _, _ := Get(ramp, 2)
			require.InDelta(t, float64(x+step-ramp.Box().X)/float64(ramp.Box().W-1), pos, 1e-6)

			s.Click(x, y, 0)
			require.Equal(t, stop, ramp.Active())
			require.Greater(t, lum(s.Frame(), x, y), 700)
			s.Click(x+step, y, 0)
			require.Equal(t, 2, ramp.Active())
			require.Greater(t, lum(s.Frame(), x+step, y), 700)
		})
	}

	ramp := rasm.Init(&Ramp{})
	s := coretest.New(rasm.Init(&column.Column{Padding: 16, Content: []rasm.Widget{ramp}}), 320, 100)

	defer s.Close()

	frame := s.Frame()

	y := ramp.Box().Y + bandH(s.Ctx.RD) + 7

	x := frame.Width() - 1
	for x >= ramp.Box().X+ramp.Box().W/2 && lum(frame, x, y) < 700 {
		x--
	}

	require.Greater(t, x, ramp.Box().X+ramp.Box().W/2, "find the white end marker")
	s.Click(x, y, 0)
	require.Equal(t, 1, ramp.Active())

	s.Press(x, y, 0)

	to := ramp.Box().X + ramp.Box().W/4
	s.Motion(to, y, 0)
	s.Release(to, y, 0)

	pos, _, _ := Get(ramp, 1)
	require.InDelta(t, float64(to-ramp.Box().X)/float64(ramp.Box().W-1), pos, 1e-6)
	require.Greater(t, lum(s.Frame(), to, ramp.Box().Y+5), 700, "active stop follows the pointer")
}

func TestRamp_Draw(t *testing.T) {
	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 260, 120)
	ramp := rasm.Init(&Ramp{})

	layoutRD := rasm.RendererOf(ramp)
	rasm.Layout(ramp, layoutRD, rasm.Tight(200, 60)).At(layoutRD, 20, 10)

	rd.Bounds = ramp.Box()
	ramp.Draw(rd)

	bh := bandH(rd)
	require.Positive(t, bh)

	// the band runs black at the left, white at the right
	left := lum(r, 22, 12+bh/2)
	right := lum(r, 217, 12+bh/2)
	mid := lum(r, 120, 12+bh/2)

	require.Less(t, left, 90)
	require.Greater(t, right, 700)
	require.Greater(t, mid, left+100)
	require.Less(t, mid, right-100)

	// the stop markers are drawn below the band
	marker := 0

	for y := 10 + bh; y < 10+bh+15; y++ {
		for x := 15; x < 230; x++ {
			if lum(r, x, y) > 200 {
				marker++
			}
		}
	}

	require.Greater(t, marker, 5)
}

func TestRamp_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	u := rd.Unit()
	ramp := rasm.Init(&Ramp{})
	require.Equal(t, a11y.RoleGroup, ramp.Meta.A11yRole)

	w, h := rasm.Layout(ramp, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, 6*u, w, 0)
	require.InDelta(t, 1.6*float32(u), h, 0)
}

func checkRampRemoval(t *testing.T, ramp *Ramp) {
	t.Helper()
	ramp.RemoveActive()
	require.Equal(t, 3, ramp.Count())
	require.Equal(t, 1, ramp.Active()) // first after sorting (pos 0)

	// down to one stop; further removes are no-ops
	ramp.RemoveActive()
	ramp.RemoveActive()
	require.Equal(t, 1, ramp.Count())
	ramp.RemoveActive()
	require.Equal(t, 1, ramp.Count())

	// interpolation and active clamp
	ramp.SetInterpolation(99)
	require.Equal(t, interpConstant, ramp.Interpolation())
	ramp.SetActive(99)
	require.Equal(t, 0, ramp.Active())
}

func lum(r *gpu.Raster, x, y int) int {
	p := pixel(r, x, y)

	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
