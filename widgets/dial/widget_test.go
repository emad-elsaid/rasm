// SPDX-License-Identifier: GPL-3.0-or-later

package dial

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestDial_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	w := rasm.Init(&Dial{Label: text.Text{String: "Gain"}})
	width, height := w.Layout(rd, rasm.Constraints{})

	rd.TextScale = 4

	largeWidth, largeHeight := w.Layout(rd, rasm.Constraints{})
	require.GreaterOrEqual(t, largeWidth, width)
	require.InDelta(t, height-rd.LayoutUnit()+rd.RowHeight(), largeHeight, 0)
	require.GreaterOrEqual(t, largeHeight-5*rd.LayoutUnit(), rd.LineHeight())

	w.Label.FontScale = 5

	_, scaledHeight := w.Layout(rd, rasm.Constraints{})
	require.Greater(t, scaledHeight, largeHeight)
	require.InDelta(t, 4, rd.TextScale, 0)

	w.Label.String = ""
	rd.TextScale = 1
	width, height = w.Layout(rd, rasm.Constraints{})
	rasm.Arrange(w, 0, 0, width, height, rd)

	x, y, radius := w.geometry()

	w.SetValue(w.Vmax)

	largeX, largeY, largeRadius := w.geometry()
	require.InDelta(t, x, largeX, 0)
	require.InDelta(t, y, largeY, 0)
	require.InDelta(t, radius, largeRadius, 0)

	rd.TextScale = 4
	largeWidth, largeHeight = w.Layout(rd, rasm.Constraints{})
	require.GreaterOrEqual(t, largeWidth, width)
	require.InDelta(t, height, largeHeight, 0)

	value, ok := w.Child(1).(*text.Text)
	require.True(t, ok)

	value.FontScale = 7

	_, valueHeight := value.LineSize(rd, w.Display())
	_, tallHeight := w.Layout(rd, rasm.Constraints{})

	require.Greater(t, valueHeight, 5*rd.LayoutUnit())
	require.GreaterOrEqual(t, tallHeight, valueHeight)

	rasm.Arrange(w, 0, 0, width, tallHeight, rd)

	_, _, tallRadius := w.geometry()
	require.InDelta(t, float64(5*rd.LayoutUnit())/2-3*float64(rd.Scale()), tallRadius, .5)

	rasm.Arrange(w, 0, 0, width, 2, rd)
	require.LessOrEqual(t, w.placedRow, w.H/3)

	_, centerY, _ := w.geometry()

	require.InDelta(t, float64(w.Y+(w.H-w.placedRow)/2), centerY, 0)
}

func TestDial_Drag(t *testing.T) {
	t.Run("step set after initialization", func(t *testing.T) {
		w := &Dial{Vmax: 10}
		s := coretest.New(w, 200, 200)

		defer s.Close()

		w.SetStep(3)
		s.Click(100, 10, 0)
		require.InDelta(t, 6, w.Value, 0)
		w.SetStep(0)
		s.Click(100, 10, 0)
		require.InDelta(t, 5, w.Value, 0)
	})
	t.Run("release completes the drag", func(t *testing.T) {
		var changes []float64

		w := rasm.Init(&Dial{
			Label:    text.Text{String: "Pan"},
			Value:    -30,
			Vmin:     -90,
			Vmax:     90,
			Step:     15,
			OnChange: func(v float64) { changes = append(changes, v) },
		})
		s := coretest.New(w, 160, 180)

		defer s.Close()

		s.Frame()
		s.Press(80, 20, 0)
		s.Motion(140, 82, 0)
		s.Release(135, 135, 0)
		require.Equal(t, []float64{0, 60, 90}, changes)
		s.Press(80, 20, 0)
		s.Release(140, 82, 0)
		require.InDelta(t, 60.0, changes[len(changes)-1], 0)
	})
	t.Run("snap and cancel", func(t *testing.T) {
		var changes []float64

		w := rasm.Init(&Dial{
			Label:    text.Text{String: "Pan"},
			Value:    -30,
			Vmin:     -90,
			Vmax:     90,
			Step:     15,
			OnChange: func(v float64) { changes = append(changes, v) },
		})
		s := coretest.New(w, 160, 180)

		defer s.Close()

		before := s.Frame().Pixels()
		s.Press(80, 20, 0)
		s.Motion(140, 82, 0)
		require.InDelta(t, 60., w.Value, 0)
		require.NotEqual(t, before, s.Frame().Pixels())
		s.Cancel(0)
		require.Equal(t, []float64{0, 60, -30}, changes)
	})
	t.Run("bottom gap holds the upper stop", func(t *testing.T) {
		w := rasm.Init(&Dial{})
		s := coretest.New(w, 160, 180)

		defer s.Close()

		s.Frame()
		s.Press(100, 130, 0)
		s.Motion(70, 130, 0)
		s.Motion(20, 100, 0)
		s.Release(20, 100, 0)
		require.InDelta(t, 1., w.Value, 0)
		s.Key("", "Left", 0)
		require.InDelta(t, .99, w.Value, 1e-10)
		s.Key("", "BackSpace", 0)

		require.Zero(t, w.Value)
	})
}

func TestDial_Key(t *testing.T) {
	w := &Dial{Value: 5, Vmax: 10, Integer: true}
	s := coretest.New(w, 200, 200)

	defer s.Close()

	s.Motion(100, 10, 0)
	s.Key("", "Right", 0)
	require.InDelta(t, 6, w.Value, 0)
}
