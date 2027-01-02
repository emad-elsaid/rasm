// SPDX-License-Identifier: GPL-3.0-or-later

package normal

import (
	"math"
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

func TestNormalGeom(t *testing.T) {
	t.Run("NormalMappingRoundTrip", func(t *testing.T) {
		n := rasm.Init(&Normal{Direction: [3]float64{0, 0, 1}})
		require.NotNil(t, n)
		require.Equal(t, "normal", n.Type())
		require.InDelta(t, 4, n.Size(), 0)

		n.X, n.Y, n.W, n.H = 20, 20, 100, 100

		cx, cy, r := normalGeom(n)

		// center points at the viewer
		require.Equal(t, 1, n.Press(&input.Event{X: int(cx), Y: int(cy)}))
		require.Equal(t, [3]float64{0, 0, 1}, n.Direction)
		require.InDelta(t, 1, n.ColorValue()[3], 1e-6)

		// right edge: +X, z = 0; top edge: +Y
		require.Equal(t, 1, n.Drag(&input.Event{X: int(cx + r), Y: int(cy)}))
		require.Equal(t, [3]float64{1, 0, 0}, n.Direction)
		require.Equal(t, 1, n.Drag(&input.Event{X: int(cx), Y: int(cy - r)}))
		require.Equal(t, [3]float64{0, 1, 0}, n.Direction)

		// outside the ball clamps to the rim
		n.Press(&input.Event{X: int(cx + 2*r), Y: int(cy)})
		require.Equal(t, [3]float64{1, 0, 0}, n.Direction)

		// a direction round-trips through the draw-space mapping
		const nx, ny = 0.25, 0.5

		n.Press(&input.Event{X: int(cx + nx*r), Y: int(cy - ny*r)})

		first := n.ColorValue()
		require.InDelta(t, nx, first[0], 1e-6)
		require.InDelta(t, ny, first[1], 1e-6)
		require.InDelta(t, math.Sqrt(1-nx*nx-ny*ny), first[2], 1e-6)
		n.Press(&input.Event{X: int(cx + first[0]*r), Y: int(cy - first[1]*r)})

		require.Equal(t, first, n.ColorValue())
	})

	t.Run("NormalColorKeepsSigns", func(t *testing.T) {
		n := rasm.Init(&Normal{Direction: [3]float64{0, 0, 1}})
		require.NotNil(t, n)
		n.SetColor(colors.Color{-0.5, 1.5, 0.25, 0.75})
		require.Equal(t, [3]float64{-0.5, 1.5, 0.25}, n.Direction)
		require.InDelta(t, 0.75, n.ColorValue()[3], 0)
	})
}

func TestNormal_Drag(t *testing.T) {
	start := [3]float64{-1, 0, 0}
	center := [3]float64{0, 0, 1}
	bottom := [3]float64{0, -1, 0}

	t.Run("edit and undo use the live direction and callback", func(t *testing.T) {
		n := rasm.Init(&Normal{})

		n.HeightUnits = 100 / float32(rasm.Unit())

		s := coretest.New(n, 100, 100)

		defer s.Close()

		s.Frame()

		n.Direction = start

		var changes [][3]float64

		n.OnChange = func(v [3]float64) {
			require.Equal(t, v, n.Direction)

			changes = append(changes, v)
		}

		s.Click(50, 50, 0)
		require.Equal(t, center, n.Direction)
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, start, n.Direction)
		require.Equal(t, [][3]float64{center, start}, changes)
	})

	t.Run("cancel restores the exact assigned direction", func(t *testing.T) {
		n := rasm.Init(&Normal{})

		n.HeightUnits = 100 / float32(rasm.Unit())

		s := coretest.New(n, 100, 100)

		defer s.Close()

		s.Frame()

		direction := [3]float64{0.6, 0.8, 0}

		n.Direction = direction

		s.Press(50, 50, 0)
		s.Cancel(0)
		require.Equal(t, direction, n.Direction)
		require.False(t, s.Ctx.History.Undo())
	})

	t.Run("returning to the same color preserves redo", func(t *testing.T) {
		n := rasm.Init(&Normal{})

		n.HeightUnits = 94 / float32(rasm.Unit())

		s := coretest.New(n, 94, 94)

		defer s.Close()

		s.Frame()
		s.Click(2, 47, 0)
		require.True(t, s.Ctx.History.Undo())

		direction := [3]float64{0.6, 0.8, 0}

		n.Direction = direction

		before := n.ColorValue()

		var changes [][3]float64

		n.OnChange = func(v [3]float64) {
			require.Equal(t, n.Direction, v)

			changes = append(changes, v)
		}

		s.Press(47, 47, 0)
		s.Release(74, 11, 0)
		require.Equal(t, before, n.ColorValue())
		require.Equal(t, [][3]float64{center, direction}, changes)

		undo, redo := s.Ctx.History.Depth()
		require.Equal(t, [2]int{0, 1}, [2]int{undo, redo})
		require.Equal(t, direction, n.Direction)
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, start, n.Direction)
	})

	t.Run("Empty disk", func(t *testing.T) {
		for _, size := range []int{4, 3} {
			n := rasm.Init(&Normal{Direction: start, OnChange: func([3]float64) { t.Error("unexpected change") }})
			s := coretest.New(n, size, size)
			s.Frame()
			s.Click(size/2, size/2, 0)
			s.Close()
			require.Equal(t, start, n.Value())
		}
	})

	t.Run("Signed undo and cancellation", func(t *testing.T) {
		var changes [][3]float64

		n := rasm.Init(&Normal{Direction: start, OnChange: func(v [3]float64) { changes = append(changes, v) }})

		n.HeightUnits = 100 / float32(rasm.Unit())

		s := coretest.New(n, 100, 100)

		defer s.Close()

		s.Frame()
		s.Click(50, 50, 0)
		require.Equal(t, center, n.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, start, n.Value())

		s.Press(50, 50, 0)
		s.Motion(50, 98, 0)
		s.Cancel(0)
		require.Equal(t, start, n.Value())
		s.Click(2, 50, 0)
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, [][3]float64{center, start, center, bottom, start, center}, changes)

		s.Press(2, 50, 0)
		s.Motion(50, 50, 0)
		s.Motion(50, 98, 0)
		s.Release(50, 98, 0)
		require.Equal(t, bottom, n.Value())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, center, n.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, start, n.Value())
		require.False(t, s.Ctx.History.Undo())
	})

	t.Run("Detach ends tracking", func(t *testing.T) {
		n := rasm.Init(&Normal{Direction: start})

		n.HeightUnits = 100 / float32(rasm.Unit())

		s := coretest.New(n, 100, 100)
		s.Frame()
		s.Press(50, 50, 0)
		s.Close()
		require.Zero(t, n.Drag(&input.Event{X: 50, Y: 98}))
		require.Equal(t, center, n.Value())
	})
}

func TestNormal_SetValue(t *testing.T) {
	n := rasm.Init(&Normal{Direction: [3]float64{}})
	s := coretest.New(n, 100, 100)

	defer s.Close()

	s.Frame()
	require.Equal(t, [3]float64{0, 0, 1}, n.Value())

	for _, scale := range []float64{math.SmallestNonzeroFloat64, math.MaxFloat64} {
		n.SetValue([3]float64{-scale, 0, -scale})
		require.InDelta(t, -math.Sqrt(.5), n.Value()[0], 1e-6)
		require.InDelta(t, -math.Sqrt(.5), n.Value()[2], 1e-6)
	}

	start := n.Value()

	s.Click(50, 50, 0)
	require.True(t, s.Ctx.History.Undo())
	require.Equal(t, start, n.Value())

	n.SetValueColor(colors.Color{float32(math.Inf(1)), 0, 0, 1})
	require.Equal(t, start, n.Value())
	n.SetValue([3]float64{math.NaN(), 0, 0})
	require.Equal(t, [3]float64{0, 0, 1}, n.Value())
}

func TestNormal_Draw(t *testing.T) {
	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 160, 160)
	n := rasm.Init(&Normal{Direction: [3]float64{0, 0, 1}})

	n.X, n.Y, n.W, n.H = 20, 20, 100, 100
	n.Draw(rd)

	cx, cy, rad := normalGeom(n)
	center := lum(r, int(cx), int(cy))
	require.Greater(t, center, 500)

	rim := lum(r, int(cx), int(cy-rad-1))
	require.Less(t, rim, 150)
	require.Greater(t, center, rim)
}

func TestNormal_Value(t *testing.T) {
	var (
		got   [3]float64
		calls []string
	)

	ball := rasm.Init(&Normal{
		Label:       "Direction",
		Direction:   [3]float64{0, -2, 0},
		HeightUnits: 5.0,
		OnChange: func(v [3]float64) {
			got = v

			calls = append(calls, "change")
		},
	})
	require.Equal(t, "normal", ball.Type())
	require.Equal(t, "Direction", ball.Label)
	require.InDelta(t, 5, ball.Size(), 1e-6)
	require.InDelta(t, 5, ball.HeightUnits, 1e-6)

	v := ball.Value()

	require.InDelta(t, 0, v[0], 1e-6)
	require.InDelta(t, -1, v[1], 1e-6)
	require.InDelta(t, 0, v[2], 1e-6)
	require.InDelta(t, -1, ball.Direction[1], 1e-6, "the normal class keeps signed components")

	ball.SetValue([3]float64{-1, 0, 0})
	require.Equal(t, []string{"change"}, calls)

	root := rasm.Init(&column.Column{Content: []rasm.Widget{ball}})
	ctx := coretest.Bind(root)

	defer ctx.Free()

	ctx.Tap = func(e rasm.Event) {
		if c, ok := e.(rasm.ChangeEvent); ok && c.N == &ball.Base {
			calls = append(calls, "tap")
		}
	}

	ball.SetValue([3]float64{1, 2, 2})
	ball.SetValue([3]float64{2, 4, 4})
	require.Equal(t, []string{"change", "tap", "change"}, calls)
	require.False(t, ctx.History.Undo())
	require.InDelta(t, 1.0/3, got[0], 1e-6)
	require.InDelta(t, 2.0/3, got[1], 1e-6)
	require.InDelta(t, 2.0/3, got[2], 1e-6)

	// aiming the sphere reports through Rasm's change event
	ctx.Configure(160, 120)
	ctx.Press(ball.X+ball.W/2, ball.Y+ball.H/2, 0)
	require.InDelta(t, 0, got[0], 1e-6)
	require.InDelta(t, 0, got[1], 1e-6)
	require.InDelta(t, 1, got[2], 1e-6)
}

func TestNormal_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	u := rd.Unit()
	normal := rasm.Init(&Normal{Direction: [3]float64{0, 0, 1}})
	require.Equal(t, a11y.RoleGroup, normal.Meta.A11yRole)

	w, h := rasm.Natural(normal, rd)
	require.InDelta(t, 4*u, w, 0)
	require.InDelta(t, 4*u, h, 0)

	normal.HeightUnits = 7
	w, h = normal.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	require.InDelta(t, 7*u, w, 0)
	require.InDelta(t, 7*u, h, 0)

	normal.HeightUnits = 0
	w, h = normal.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	require.InDelta(t, 4*u, w, 0)
	require.InDelta(t, 4*u, h, 0)
	require.InDelta(t, 4, normal.Size(), 0)
}

func lum(r *gpu.Raster, x, y int) int {
	p := pixel(r, x, y)

	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
