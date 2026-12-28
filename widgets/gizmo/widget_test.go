// SPDX-License-Identifier: GPL-3.0-or-later

package gizmo

import (
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestGizmo_Drag(t *testing.T) {
	t.Run("release completes the drag", func(t *testing.T) {
		var changes [][3]float64

		g := rasm.Init(&Gizmo{
			Value:    Transform{},
			OnChange: func(v Transform) { changes = append(changes, v.Translation) },
		})
		s := coretest.New(g, 200, 200)

		defer s.Close()

		s.Frame()
		s.Press(100, 100, 0)
		s.Motion(120, 90, 0)
		s.Release(130, 80, 0)
		require.Equal(t, [][3]float64{{20, 10}, {30, 20}}, changes)
		s.Press(130, 80, 0)
		s.Release(100, 100, 0)
		require.Equal(t, [3]float64{}, changes[len(changes)-1])
	})

	t.Run("scene receives misses and center moves both axes", func(t *testing.T) {
		clicks := 0
		scene := rasm.Init(&button.Button{Caption: text.Text{Text: "Scene"}, OnClick: func() { clicks++ }})

		var changes [][3]float64

		g := rasm.Init(&Gizmo{
			Value: Transform{},
			Snap:  10,
			OnChange: func(v Transform) {
				changes = append(changes, v.Translation)
			},
		})
		fill := frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1}
		root := rasm.Init(&frame.Frame{Content: []rasm.Widget{scene, g}})
		root.SetChildLayout(g, fill)
		root.SetChildLayout(scene, fill)

		s := coretest.New(root, 200, 200)

		defer s.Close()

		s.Frame()
		s.Click(20, 20, 0)
		s.Press(102, 100, 0)
		s.Motion(125, 84, 0)
		s.Motion(125, 84, input.Shift)
		s.Release(125, 84, input.Shift)
		require.Equal(t, [][3]float64{{20, 20}, {23, 16}}, changes)
		require.Equal(t, 1, clicks)
	})

	t.Run("projected Z rejects perpendicular drift", func(t *testing.T) {
		g := rasm.Init(&Gizmo{Value: Transform{}, Axes: [3]complex128{1, -1i, -.5 + .5i}})
		s := coretest.New(g, 200, 200)

		defer s.Close()

		s.Frame()
		s.Press(70, 130, 0)
		s.Motion(65, 145, 0)
		s.Release(65, 145, 0)
		require.Equal(t, [3]float64{0, 0, 20}, g.Transform().Translation)
	})

	t.Run("rotation crosses the branch cut", func(t *testing.T) {
		g := rasm.Init(&Gizmo{Value: Transform{}, Mode: Rotate, Snap: math.Pi / 4})
		s := coretest.New(g, 200, 200)

		defer s.Close()

		s.Frame()
		s.Press(100, 24, 0)
		s.Motion(24, 100, 0)
		s.Motion(100, 176, 0)
		s.Motion(176, 100, 0)
		s.Release(176, 100, 0)
		require.InDelta(t, 1.5*math.Pi, g.Transform().Rotation[2], 1e-8)
	})

	t.Run("projected ellipse measures model angle", func(t *testing.T) {
		g := rasm.Init(
			&Gizmo{Value: Transform{}, Mode: Rotate, Axes: [3]complex128{1, -.5i, .866i}, Snap: math.Pi / 12},
		)
		s := coretest.New(g, 200, 200)

		defer s.Close()

		s.Frame()
		s.Press(154, 73, 0)
		s.Motion(46, 73, 0)
		s.Release(46, 73, 0)
		require.InDelta(t, math.Pi/2, g.Transform().Rotation[2], 1e-8)
	})

	t.Run("projected depth face anchors its opposite", func(t *testing.T) {
		g := rasm.Init(&Gizmo{Value: Transform{}, Mode: Bounds, Axes: [3]complex128{1, -1i, -.5 + .5i}})
		s := coretest.New(g, 200, 200)

		defer s.Close()

		s.Frame()
		s.Press(80, 120, 0)
		s.Motion(70, 130, 0)
		s.Release(70, 130, 0)
		require.Equal(t, [3]float64{1, 1, 1.25}, g.Transform().Scale)
		require.Equal(t, [3]float64{0, 0, 10}, g.Transform().Translation)
	})

	t.Run("axis scale", func(t *testing.T) {
		g := rasm.Init(&Gizmo{Value: Transform{}, Mode: Scale, Snap: .25})
		s := coretest.New(g, 200, 200)

		defer s.Close()

		s.Frame()
		s.Press(176, 100, 0)
		s.Motion(140, 120, 0)
		s.Release(140, 120, 0)
		require.Equal(t, [3]float64{.5, 1, 1}, g.Transform().Scale)
	})

	t.Run("opposite corner stays fixed", func(t *testing.T) {
		g := rasm.Init(&Gizmo{Value: Transform{}, Mode: Bounds})
		s := coretest.New(g, 200, 200)

		defer s.Close()

		s.Frame()
		s.Press(140, 60, 0)
		s.Motion(160, 80, 0)
		s.Release(160, 80, 0)
		require.Equal(t, [3]float64{1.25, .75, 1}, g.Transform().Scale)
		require.Equal(t, [3]float64{10, -10}, g.Transform().Translation)
	})
}
