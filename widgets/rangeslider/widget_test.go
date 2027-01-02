// SPDX-License-Identifier: GPL-3.0-or-later

package rangeslider

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestRangeSlider_Drag(t *testing.T) {
	t.Run("Cancel preserves undo", func(t *testing.T) {
		w := rasm.Init(&RangeSlider{Low: .2, High: .7})
		s := coretest.New(w, 300, 160)

		defer s.Close()

		s.Frame()

		s.Ctx.History.Limit = 1
		s.Click(135, 10, 0)
		s.Press(170, 10, 0)
		s.Motion(200, 10, 0)
		s.Cancel(0)
		require.True(t, s.Ctx.History.Undo())

		x, y := w.Values()
		require.Equal(t, []float64{.2, .7}, []float64{x, y})
	})

	t.Run("Undo after switching handles", func(t *testing.T) {
		w := rasm.Init(&RangeSlider{Low: .2, High: .7})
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

	t.Run("track click eases but a drag takes over immediately", func(t *testing.T) {
		w := rasm.Init(&RangeSlider{Low: .1, High: .9})
		s := coretest.New(w, 210, 56)

		defer s.Close()

		s.Motion(80, 42, 0)

		start := s.Frame()
		s.Press(80, 42, 0)
		require.Greater(t, w.ScalarValue(), .3)

		first := s.Frame()
		s.Advance(60 * time.Millisecond)

		middle := s.Frame()

		const sample = 42*210 + 45

		require.Equal(t, start.Pixels()[sample], first.Pixels()[sample])
		require.NotEqual(t, first.Pixels()[sample], middle.Pixels()[sample])

		s.Motion(20, 42, 0)
		s.Release(20, 42, 0)
		require.Less(t, w.ScalarValue(), .1)

		end := s.Frame()
		require.Equal(t, start.Pixels()[sample], end.Pixels()[sample])
		require.False(t, s.Ctx.Animating())
	})
	t.Run("release completes the drag", func(t *testing.T) {
		var changes [][2]float64

		w := rasm.Init(&RangeSlider{
			Low:      .5,
			High:     .5,
			Step:     .25,
			OnChange: func(a, b float64) { changes = append(changes, [2]float64{a, b}) },
		})
		s := coretest.New(w, 210, 40)

		defer s.Close()

		s.Frame()
		s.Press(105, 30, 0)
		s.Motion(159, 30, 0)
		s.Release(240, 30, 0)
		require.Equal(t, [][2]float64{{.5, .75}, {.5, 1}}, changes)
		s.Press(105, 30, 0)
		s.Release(0, 30, 0)
		require.Equal(t, [2]float64{0, 1}, changes[len(changes)-1])
	})
	t.Run("clamp against peer and cancel", func(t *testing.T) {
		var changes [][2]float64

		w := rasm.Init(&RangeSlider{
			Label:    text.Text{String: "Frames"},
			Low:      8,
			High:     2,
			Max:      10,
			Step:     1,
			OnChange: func(a, b float64) { changes = append(changes, [2]float64{a, b}) },
		})
		s := coretest.New(w, 210, 40)

		defer s.Close()

		s.Frame()
		s.Press(46, 30, 0)
		s.Motion(107, 30, 0)
		s.Motion(240, 30, 0)
		s.Motion(250, 30, 0)
		s.Cancel(0)
		require.Equal(t, [][2]float64{{5, 8}, {8, 8}, {2, 8}}, changes)
	})
	t.Run("separate overlapping handles then switch by keyboard", func(t *testing.T) {
		w := rasm.Init(&RangeSlider{Low: .5, High: .5, Step: .25})
		s := coretest.New(w, 210, 40)

		defer s.Close()

		s.Frame()
		s.Press(105, 30, 0)
		s.Motion(159, 30, 0)
		s.Release(159, 30, 0)
		require.InDelta(t, .75, w.ScalarValue(), 0)
		s.Key("", "space", 0)
		s.Key("", "Left", 0)

		lo, hi := w.Values()

		require.InDelta(t, .25, lo, 0)
		require.InDelta(t, .75, hi, 0)
	})
}
