// SPDX-License-Identifier: GPL-3.0-or-later

package rangeslider

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/stretchr/testify/require"
)

func TestRangeSlider_Drag(t *testing.T) {
	t.Run("release completes the drag", func(t *testing.T) {
		var changes [][2]float64
		w := New("", .5, .5, Opt{
			Step: .25, OnChange: func(a, b float64) { changes = append(changes, [2]float64{a, b}) },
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
		w := New(
			"Frames",
			8,
			2,
			Opt{Max: 10, Step: 1, OnChange: func(a, b float64) { changes = append(changes, [2]float64{a, b}) }},
		)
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
		w := New("", .5, .5, Opt{Step: .25})
		s := coretest.New(w, 210, 40)
		defer s.Close()
		s.Frame()
		s.Press(105, 30, 0)
		s.Motion(159, 30, 0)
		s.Release(159, 30, 0)
		require.Equal(t, .75, w.ScalarValue())
		s.Key("", "space", 0)
		s.Key("", "Left", 0)
		lo, hi := w.Values()
		require.Equal(t, .25, lo)
		require.Equal(t, .75, hi)
	})
}
