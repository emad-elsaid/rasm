// SPDX-License-Identifier: GPL-3.0-or-later

package xypad

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestXYPad_Drag(t *testing.T) {
	t.Run("Detach ends drag", func(t *testing.T) {
		w := rasm.Init(&XYPad{XValue: .2, YValue: .7})
		s := coretest.New(w, 300, 160)
		s.Frame()
		s.Press(135, 10, 0)
		s.Close()
		require.False(t, w.dragging)
	})

	t.Run("Cancel preserves redo", func(t *testing.T) {
		w := rasm.Init(&XYPad{XValue: .2, YValue: .7})
		s := coretest.New(w, 300, 160)

		defer s.Close()

		s.Frame()

		s.Ctx.History.Limit = 1
		s.Click(135, 10, 0)
		require.True(t, s.Ctx.History.Undo())
		s.Press(170, 10, 0)
		s.Motion(200, 10, 0)
		s.Cancel(0)
		require.True(t, s.Ctx.History.Redo())
	})

	t.Run("Undo both axes after switching", func(t *testing.T) {
		w := rasm.Init(&XYPad{XValue: .2, YValue: .7})
		s := coretest.New(w, 300, 160)

		defer s.Close()

		s.Frame()
		s.Press(135, 10, 0)
		s.Motion(160, 10, 0)
		s.Release(160, 10, 0)

		x, y := w.Values()

		s.Key("", "space", 0)
		require.True(t, s.Ctx.History.Undo())

		a, b := w.Values()
		require.Equal(t, []float64{.2, .7}, []float64{a, b})
		require.True(t, s.Ctx.History.Redo())

		a, b = w.Values()
		require.Equal(t, []float64{x, y}, []float64{a, b})
	})

	t.Run("release completes the drag", func(t *testing.T) {
		var changes [][2]float64

		w := rasm.Init(&XYPad{
			Horizontal: Axis{Step: .5},
			Vertical:   Axis{Step: .5},
			OnChange:   func(x, y float64) { changes = append(changes, [2]float64{x, y}) },
		})
		s := coretest.New(w, 200, 220)

		defer s.Close()

		s.Frame()
		s.Press(100, 100, 0)
		s.Motion(-20, -30, 0)
		s.Release(230, 240, 0)
		require.Equal(t, [][2]float64{{.5, .5}, {0, 1}, {1, 0}}, changes)
		s.Press(100, 100, 0)
		s.Release(-20, -30, 0)
		require.Equal(t, [2]float64{0, 1}, changes[len(changes)-1])
	})
	t.Run("caption is outside the plot", func(t *testing.T) {
		w := rasm.Init(&XYPad{Label: text.Text{String: "Position"}, XValue: .5, YValue: .5})
		s := coretest.New(w, 200, 280)

		defer s.Close()

		s.Frame()
		s.Click(20, w.Y+w.H-2, 0)

		x, y := w.Values()
		require.InDelta(t, .5, x, 0)
		require.InDelta(t, .5, y, 0)
	})
	t.Run("signed axes snap independently and cancel atomically", func(t *testing.T) {
		var changes [][2]float64

		w := rasm.Init(&XYPad{
			Label:      text.Text{String: "Offset"},
			Horizontal: Axis{Min: -2, Max: 2, Step: 1},
			Vertical:   Axis{Max: 10, Step: 2},
			OnChange:   func(x, y float64) { changes = append(changes, [2]float64{x, y}) },
		})
		s := coretest.New(w, 200, 220)

		defer s.Close()

		s.Frame()
		s.Press(149, 46, 0)
		s.Motion(-20, -30, 0)
		s.Cancel(0)
		require.Equal(t, [][2]float64{{1, 8}, {-2, 10}, {0, 0}}, changes)
	})
	t.Run("keyboard selects accessible axis", func(t *testing.T) {
		w := rasm.Init(&XYPad{Vertical: Axis{Max: 10, Step: 2}})
		s := coretest.New(w, 200, 280)

		defer s.Close()

		s.Frame()

		r := w.plot(rasm.RendererOf(w))

		s.Click(r.Min.X, r.Max.Y-1, 0)
		s.Key("", "Up", 0)
		require.InDelta(t, 2., w.ScalarValue(), 0)

		_, hi, step, _, _ := w.Bounds()
		require.InDelta(t, 10., hi, 0)
		require.InDelta(t, 2., step, 0)
		s.Key("", "Right", 0)
		require.InDelta(t, .01, w.ScalarValue(), 0)
	})
}
