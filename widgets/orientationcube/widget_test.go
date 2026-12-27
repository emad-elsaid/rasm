// SPDX-License-Identifier: GPL-3.0-or-later

package orientationcube

import (
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

func TestOrientationCube_Release(t *testing.T) {
	t.Run("release completes the drag", func(t *testing.T) {
		var changes []View

		w := rasm.Init(&OrientationCube{
			Orientation: View{},
			Snap:        math.Pi / 4,
			OnChange:    func(v View) { changes = append(changes, v) },
		})
		s := coretest.New(w, 200, 200)

		defer s.Close()

		s.Frame()
		s.Press(100, 100, 0)
		s.Release(62, 150, 0)
		require.Equal(t, []View{{Yaw: math.Pi / 4, Pitch: math.Pi / 4}}, changes)
	})

	t.Run("cancel restores the view without replaying the orbit", func(t *testing.T) {
		var changes []View

		w := rasm.Init(&OrientationCube{
			Orientation: View{},
			Snap:        math.Pi / 4,
			OnChange:    func(v View) { changes = append(changes, v) },
		})
		s := coretest.New(w, 200, 200)

		defer s.Close()

		s.Frame()
		s.Press(100, 100, 0)
		s.Motion(62, 110, 0)
		s.Cancel(0)
		require.Equal(t, []View{{Yaw: math.Pi / 4}, {}}, changes)
	})

	t.Run("right face aligns the camera", func(t *testing.T) {
		var got []View

		w := rasm.Init(
			&OrientationCube{Orientation: View{Yaw: math.Pi / 4}, OnChange: func(v View) { got = append(got, v) }},
		)
		s := coretest.New(w, 200, 200)

		defer s.Close()

		s.Frame()
		require.Nil(t, rasm.Hit(w, 5, 5))
		s.Click(140, 100, 0)
		require.Equal(t, []View{{Yaw: math.Pi / 2}}, got)
		require.InDelta(t, 0, real(w.View().Axes()[0]), 1e-8)
		require.InDelta(t, -1, real(w.View().Axes()[2]), 1e-8)
	})

	t.Run("orbit snaps without a second face selection", func(t *testing.T) {
		w := rasm.Init(&OrientationCube{Orientation: View{}, Snap: math.Pi / 4})
		s := coretest.New(w, 200, 200)

		defer s.Close()

		s.Frame()
		s.Press(100, 100, 0)
		s.Motion(62, 110, 0)
		s.Release(62, 110, 0)
		require.Equal(t, View{Yaw: math.Pi / 4}, w.View())
		s.Press(100, 100, 0)
		s.Motion(100, 250, 0)
		s.Release(100, 250, 0)
		require.InDelta(t, math.Pi/2, w.View().Pitch, 1e-8)
	})
}
