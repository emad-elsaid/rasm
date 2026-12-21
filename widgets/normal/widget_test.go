// SPDX-License-Identifier: GPL-3.0-or-later

package normal

import (
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestNormalGeom(t *testing.T) {
	t.Run("NormalMappingRoundTrip", func(t *testing.T) {
		rasm.SetScale(1)

		n := New("", [3]float64{0, 0, 1}, Opt{})
		require.NotNil(t, n)
		require.Equal(t, "normal", n.Type())
		require.InDelta(t, 4, n.HeightUnits, 0)

		n.X, n.Y, n.W, n.H = 20, 20, 100, 100

		cx, cy, r := normalGeom(n)

		// center points at the viewer
		require.Equal(t, 1, n.Press(&rasm.InputEvent{X: int(cx), Y: int(cy)}))
		require.InDelta(t, 0, n.Color[0], 1e-6)
		require.InDelta(t, 0, n.Color[1], 1e-6)
		require.InDelta(t, 1, n.Color[2], 1e-6)
		require.InDelta(t, 1, n.Color[3], 1e-6)

		// right edge: +X, z = 0; top edge: +Y
		require.Equal(t, 1, n.Drag(&rasm.InputEvent{X: int(cx + r), Y: int(cy)}))
		require.InDelta(t, 1, n.Color[0], 1e-6)
		require.InDelta(t, 0, n.Color[1], 1e-6)
		require.InDelta(t, 0, n.Color[2], 1e-6)
		require.Equal(t, 1, n.Drag(&rasm.InputEvent{X: int(cx), Y: int(cy - r)}))
		require.InDelta(t, 0, n.Color[0], 1e-6)
		require.InDelta(t, 1, n.Color[1], 1e-6)
		require.InDelta(t, 0, n.Color[2], 1e-6)

		// outside the ball clamps to the rim
		n.Press(&rasm.InputEvent{X: int(cx + 2*r), Y: int(cy)})
		require.InDelta(t, 1, n.Color[0], 1e-6)
		require.InDelta(t, 0, n.Color[2], 1e-6)

		// a direction round-trips through the draw-space mapping
		const nx, ny = 0.25, 0.5

		n.Press(&rasm.InputEvent{X: int(cx + nx*r), Y: int(cy - ny*r)})

		first := n.Color
		require.InDelta(t, nx, first[0], 1e-6)
		require.InDelta(t, ny, first[1], 1e-6)
		require.InDelta(t, math.Sqrt(1-nx*nx-ny*ny), first[2], 1e-6)
		n.Press(&rasm.InputEvent{X: int(cx + first[0]*r), Y: int(cy - first[1]*r)})

		require.InDelta(t, first[0], n.Color[0], 1e-6)
		require.InDelta(t, first[1], n.Color[1], 1e-6)
		require.InDelta(t, first[2], n.Color[2], 1e-6)
	})

	t.Run("NormalColorKeepsSigns", func(t *testing.T) {
		n := New("", [3]float64{0, 0, 1}, Opt{})
		require.NotNil(t, n)
		n.SetColor([4]float32{-0.5, 1.5, 0.25, 1})
		require.InDelta(t, -0.5, n.Color[0], 1e-6)
		require.InDelta(t, 1.5, n.Color[1], 1e-6)
	})
}

func TestNormal_Draw(t *testing.T) {
	rasm.SetScale(1)

	r := drawRig(160, 160)
	n := New("", [3]float64{0, 0, 1}, Opt{})

	n.X, n.Y, n.W, n.H = 20, 20, 100, 100
	n.Draw(testRD)

	cx, cy, rad := normalGeom(n)
	center := lum(r, int(cx), int(cy))
	require.Greater(t, center, 500)

	rim := lum(r, int(cx), int(cy-rad-1))
	require.Less(t, rim, 150)
	require.Greater(t, center, rim)
}

func TestBallValue(t *testing.T) {
	var got [3]float64

	ball := New("Direction", [3]float64{0, -2, 0}, Opt{
		Size:     new(5.0),
		OnChange: func(v [3]float64) { got = v },
	})
	require.Equal(t, "normal", ball.Type())
	require.Equal(t, "Direction", ball.Label)
	require.InDelta(t, 5, BallSize(ball), 1e-6)
	require.InDelta(t, 5, ball.HeightUnits, 1e-6)

	v := BallValue(ball)

	require.InDelta(t, 0, v[0], 1e-6)
	require.InDelta(t, -1, v[1], 1e-6)
	require.InDelta(t, 0, v[2], 1e-6)
	require.InDelta(t, -1, ball.Color[1], 1e-6, "the normal class keeps signed components")

	root := column.New(column.Opt{}, ball)
	ctx := coretest.Bind(root)

	SetNormalBallValue(ball, [3]float64{1, 2, 2})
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

func TestNormal_Measure(t *testing.T) {
	rasm.SetScale(1)

	u := testRD.Unit()
	normal := New("", [3]float64{0, 0, 1}, Opt{})
	require.Equal(t, rasm.RoleGroup, normal.Meta.A11yRole)

	w, h := rasm.Natural(normal, testRD)
	require.Equal(t, 4*u, w)
	require.Equal(t, 4*u, h)
}

func lum(r *gpu.Raster, x, y int) int {
	p := pixel(r, x, y)

	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
