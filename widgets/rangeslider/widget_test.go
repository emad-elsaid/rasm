// SPDX-License-Identifier: GPL-3.0-or-later

package rangeslider

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestRangeSlider_Layout(t *testing.T) {
	t.Run("value change invalidates natural width", func(t *testing.T) {
		w := rasm.Init(&RangeSlider{Label: text.Text{String: "Position"}, High: 1})
		s := coretest.New(w, 400, 100)

		defer s.Close()

		s.Ctx.RD.TextScale = 1.5
		s.Frame()

		before, _ := rasm.Natural(w, s.Ctx.RD)
		w.SetValues(.12345, .67891)

		after, _ := rasm.Natural(w, s.Ctx.RD)
		require.Greater(t, after, before)
	})

	rd := rasm.NewRenderer()
	w := rasm.Init(&RangeSlider{Label: text.Text{String: "Range"}})
	width, height := w.Layout(rd, rasm.Constraints{})
	rasm.Arrange(w, 0, 0, width, height, rd)

	span := w.trackSpan

	rasm.Arrange(w, 0, 0, width+40, height, rd)
	require.Equal(t, span+40, w.trackSpan)

	rd.TextScale = 1.5

	largeWidth, largeHeight := w.Layout(rd, rasm.Constraints{})
	require.InDelta(t, width, largeWidth, 0)

	require.Greater(t, largeHeight, height)

	w.Label.FontScale = 3

	scaledWidth, scaledHeight := w.Layout(rd, rasm.Constraints{})
	require.InDelta(t, width, scaledWidth, 0)
	require.Greater(t, scaledHeight, largeHeight)
	require.InDelta(t, 1.5, rd.TextScale, 0)

	w.Label.String = ""

	_, hiddenHeight := w.Layout(rd, rasm.Constraints{})
	require.InDelta(t, largeHeight, hiddenHeight, 0)

	w.valueCaption.FontScale = 5

	_, valueHeight := w.valueCaption.LineSize(rd, w.Display())

	_, scaledHeight = w.Layout(rd, rasm.Constraints{})
	require.GreaterOrEqual(t, scaledHeight-rd.LayoutUnit(), valueHeight)

	w.valueCaption.SetVisible(false)

	_, hiddenHeight = w.Layout(rd, rasm.Constraints{})
	require.InDelta(t, 2*rd.LayoutUnit(), hiddenHeight, 0)
}

func TestRangeSlider_Drag(t *testing.T) {
	t.Run("drag grows natural width without moving track", func(t *testing.T) {
		w := rasm.Init(&RangeSlider{Label: text.Text{String: "Long position label"}, High: 1})
		root := rasm.Init(&flex.Flex{Content: []rasm.Widget{w}})

		root.Justify = flex.Center

		s := coretest.New(root, 1000, 100)

		defer s.Close()

		s.Ctx.SetFontSize(24)
		s.Frame()

		before := w.W
		start, span := w.trackStart, w.trackSpan
		x, y := start+span/3, w.Y+w.H*3/4
		s.Press(start, y, 0)
		s.Motion(x, y, 0)
		s.Frame()

		require.Greater(t, w.W, before)

		captionWidth, _ := w.captionSize(s.Ctx.RD)

		require.GreaterOrEqual(t, float32(w.W), captionWidth)
		require.Equal(t, []int{start, span}, []int{w.trackStart, w.trackSpan})
		s.Motion(start+span/2, y, 0)
		s.Frame()
		require.InDelta(t, .5, w.Low, .01)
		require.Equal(t, []int{start, span}, []int{w.trackStart, w.trackSpan})
		s.Release(x, y, 0)
		require.InDelta(t, 1.0/3, w.Low, .01)
		require.InDelta(t, 1, w.High, 0)
	})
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
