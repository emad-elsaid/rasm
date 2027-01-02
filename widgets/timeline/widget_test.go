// SPDX-License-Identifier: GPL-3.0-or-later

package timeline_test

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/stretchr/testify/require"
)

func TestTimeline_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	w := rasm.Init(&timeline.Timeline{Rows: 2})
	width, _ := w.Layout(rd, rasm.Constraints{})

	rd.TextScale = 4

	largeWidth, height := w.Layout(rd, rasm.Constraints{})
	require.InDelta(t, width, largeWidth, 0)
	require.GreaterOrEqual(t, height-rd.RowHeight(), 2*(rd.LineHeight()+4))
}

func TestTimeline_Init(t *testing.T) {
	t.Run("event edges follow fractional time and track divisions", func(t *testing.T) {
		child := rasm.Init(&button.Button{String: "Event"})
		w := rasm.Init(&timeline.Timeline{Rows: 2})
		w.SetEvents([]timeline.Event{{Start: 0.25, Duration: 0.5, Track: 1, Child: child}})

		rd := rasm.NewRenderer()
		rasm.Arrange(w, 0.25, 0.125, 202, 101, rd)

		top := 0.125 + rd.LayoutUnit() + (101-rd.LayoutUnit())/2
		require.Equal(t, rasm.R(50.5, top+2, 100.5, (101-rd.LayoutUnit())/2-4), child.LayoutRect)
	})

	t.Run("fractional grid includes the first tick and excludes the end", func(t *testing.T) {
		var ticks []string

		w := rasm.Init(&timeline.Timeline{
			Step: 0.01,
			Format: func(at float64) string {
				text := fmt.Sprintf("%.2f", at)

				ticks = append(ticks, text)

				return text
			},
		})
		w.SetView(0.07, 0.11)

		ctx := coretest.Bind(w)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(561, 80), 561, 80, true)
		require.NoError(t, drawErr)
		require.Equal(t, []string{"0.07", "0.08", "0.09", "0.10"}, ticks)
	})
	t.Run("scrubbing to a frame keeps the playhead on its ruler line", func(t *testing.T) {
		var seek float64

		w := rasm.Init(&timeline.Timeline{
			Step:   1,
			Format: func(at float64) string { return fmt.Sprintf("%.0f f", at) },
			OnSeek: func(at float64) { seek = at },
		})
		w.SetView(0, 35)

		ctx := coretest.Bind(w)

		defer ctx.Free()

		dst := gpu.NewRaster(561, 80)
		_, drawErr := ctx.Render(dst, 561, 80, true)
		require.NoError(t, drawErr)

		row := dst.Pixels()[50*561 : 51*561]
		for j, x := range []int{144, 288, 432} {
			line := row[x]
			require.NotEqual(t, row[x-1], line)
			ctx.Press(x, 5, 0)
			ctx.Release(x, 5, 0)

			_, drawErr := ctx.Render(dst, 561, 80, false)
			require.NoError(t, drawErr)
			require.InDelta(t, float64(9*(j+1)), seek, 0)
			require.NotEqual(t, line, row[x])
			require.Equal(t, row[x-1], row[x+1])
		}
	})
	t.Run("touching decimal endpoints are not overlaps", func(t *testing.T) {
		w := rasm.Init(&timeline.Timeline{Editable: true, NoOverlap: true, Step: 0.1})
		w.SetEvents([]timeline.Event{{Duration: 0.2}, {Start: 0.3, Duration: 0.2}})

		ctx := coretest.Bind(w)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(401, 80), 401, 80, true)
		require.NoError(t, drawErr)
		ctx.Press(40, 50, 0)
		ctx.Motion(80, 50, 0)
		ctx.Release(80, 50, 0)
		require.InDelta(t, 0.1, w.Events()[0].Start, 0)
		w.SetView(0, 2)
		w.SetEvents([]timeline.Event{{Start: 1.2, Duration: 0.2}, {Start: 0.3, Duration: 0.2}})

		_, drawErr = ctx.Render(gpu.NewRaster(401, 80), 401, 80, true)

		require.NoError(t, drawErr)
		ctx.Press(260, 50, 0)
		ctx.Motion(40, 50, 0)
		ctx.Release(40, 50, 0)
		require.InDelta(t, 0.1, w.Events()[0].Start, 0)
	})
	t.Run("changing selection discards active preview", func(t *testing.T) {
		w := rasm.Init(&timeline.Timeline{Editable: true, Step: 1})
		w.SetView(0, 100)
		w.SetEvents([]timeline.Event{{Start: 10, Duration: 20}})

		ctx := coretest.Bind(w)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(401, 80), 401, 80, true)
		require.NoError(t, drawErr)
		ctx.Press(80, 50, 0)
		ctx.Motion(100, 50, 0)
		require.InDelta(t, 15.0, w.Events()[0].Start, 0)
		w.Select(-1)
		ctx.Cancel(0)
		require.InDelta(t, 10.0, w.Events()[0].Start, 0)
	})
	t.Run("drag a clipped clip then cancel", func(t *testing.T) {
		w := rasm.Init(&timeline.Timeline{Editable: true, Step: 1})
		w.SetView(20, 120)
		w.SetEvents([]timeline.Event{{Start: 10, Duration: 50}})

		ctx := coretest.Bind(w)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(401, 80), 401, 80, true)
		require.NoError(t, drawErr)
		ctx.Press(80, 50, 0)
		ctx.Motion(100, 50, 0)
		require.InDelta(t, 15.0, w.Events()[0].Start, 0)
		ctx.Cancel(0)
		require.InDelta(t, 10.0, w.Events()[0].Start, 0)
	})
	t.Run("move selected events between tracks and snap as a group", func(t *testing.T) {
		var saved []timeline.Event

		w := rasm.Init(
			&timeline.Timeline{Rows: 2, Editable: true, Step: 1, OnEdit: func(es []timeline.Event) { saved = es }},
		)
		w.SetView(0, 100)
		w.SetEvents([]timeline.Event{{Start: 10, Duration: 20}, {Start: 40}})

		ctx := coretest.Bind(w)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(401, 120), 401, 120, true)
		require.NoError(t, drawErr)
		ctx.Press(80, 45, 0)
		ctx.Release(80, 45, 0)
		ctx.Press(160, 45, input.Ctrl)
		ctx.Release(160, 45, input.Ctrl)
		require.Equal(t, []int{0, 1}, w.Selection())
		ctx.Press(80, 45, 0)
		ctx.Motion(100, 95, 0)

		require.Nil(t, saved)
		ctx.Release(121, 95, 0)
		require.Equal(t, []timeline.Event{{Start: 20, Duration: 20, Track: 1}, {Start: 50, Track: 1}}, saved)
	})

	t.Run("trim both ends and reject overlap", func(t *testing.T) {
		commits := 0
		w := rasm.Init(
			&timeline.Timeline{Editable: true, NoOverlap: true, Step: 1, OnEdit: func([]timeline.Event) { commits++ }},
		)
		w.SetView(0, 100)
		w.SetEvents([]timeline.Event{{Start: 10, Duration: 20}, {Start: 40, Duration: 20}})

		ctx := coretest.Bind(w)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(401, 80), 401, 80, true)
		require.NoError(t, drawErr)

		drag := func(x, to int) {
			ctx.Press(x, 50, 0)
			ctx.Motion(to, 50, 0)
			ctx.Release(to, 50, 0)
		}
		drag(41, 61)
		drag(119, 159)
		drag(159, 179)
		require.Equal(t, 2, commits)
		require.Equal(t, timeline.Event{Start: 15, Duration: 25}, w.Events()[0])
	})
	t.Run("reverse time range", func(t *testing.T) {
		var start, end float64

		w := rasm.Init(&timeline.Timeline{Step: 1, OnRange: func(a, b float64) { start, end = a, b }})
		w.SetView(0, 100)

		ctx := coretest.Bind(w)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(401, 80), 401, 80, true)
		require.NoError(t, drawErr)
		ctx.Press(320, 5, input.Shift)
		ctx.Motion(100, 5, input.Shift)
		ctx.Release(79, 5, input.Shift)
		require.InDelta(t, 20.0, start, 0)
		require.InDelta(t, 80.0, end, 0)
	})
	t.Run("fixed headers and full child width under clipping", func(t *testing.T) {
		a := rasm.Init(&button.Button{String: "A"})
		b := rasm.Init(&button.Button{String: "B"})
		w := rasm.Init(
			&timeline.Timeline{Rows: 2, Tracks: []timeline.Track{{Label: "Video", Height: 2}, {Label: "Audio"}}},
		)
		w.SetEvents([]timeline.Event{{Duration: 1, Child: a}, {Duration: 1, Track: 1, Child: b}})

		ctx := coretest.Bind(w)

		defer ctx.Free()

		frame := gpu.NewRaster(401, 140)
		_, drawErr := ctx.Render(frame, 401, 140, true)
		require.NoError(t, drawErr)
		require.Positive(t, a.X)
		require.InDelta(t, 2*(b.LayoutRect.H()+4), a.LayoutRect.H()+4, 1e-5)

		width := a.W

		w.SetView(0.25, 0.75)

		_, drawErr = ctx.Render(frame, 401, 140, false)

		require.NoError(t, drawErr)
		require.Equal(t, 2*width, a.W)
		require.Same(t, &w.Base, rasm.Hit(w, 5, 50))
	})
	t.Run("horizontal scroll repaints without a full frame", func(t *testing.T) {
		w := rasm.Init(&timeline.Timeline{})
		w.SetEvents([]timeline.Event{{Start: 0.5, Duration: 0.1, BackgroundColor: colors.ARGB(0xffc81414)}})

		ctx := coretest.Bind(w)

		defer ctx.Free()

		frame := gpu.NewRaster(401, 80)
		_, drawErr := ctx.Render(frame, 401, 80, true)
		require.NoError(t, drawErr)

		before := frame.Pixels()[50*401+170]

		ctx.ScrollPx(200, 50, 40, 0, 0)

		_, drawErr = ctx.Render(frame, 401, 80, false)
		require.NoError(t, drawErr)
		require.NotEqual(t, before, frame.Pixels()[50*401+170])
	})
	t.Run("points over intervals and track scrolling", func(t *testing.T) {
		var picks []int

		w := rasm.Init(&timeline.Timeline{OnSelect: func(i int) { picks = append(picks, i) }})
		w.SetView(-5, 5)
		w.SetEvents([]timeline.Event{{Start: -10, Duration: 12}, {Start: 0}, {Start: 0, Track: 1}})

		ctx := coretest.Bind(w)

		defer ctx.Free()

		frame := gpu.NewRaster(401, 80)
		_, drawErr := ctx.Render(frame, 401, 80, true)
		require.NoError(t, drawErr)

		click := func(x int) {
			ctx.Press(x, 50, 0)
			ctx.Release(x, 50, 0)
		}
		click(80)
		click(200)
		ctx.Wheel(200, 50, -1, 0)

		_, drawErr = ctx.Render(frame, 401, 80, true)
		require.NoError(t, drawErr)

		click(200)
		require.Equal(t, []int{0, 1, 2}, picks)
		require.Equal(t, 2, w.Selected())
	})
	t.Run("snap scrub and pointer anchored zoom", func(t *testing.T) {
		var seeks []float64

		w := rasm.Init(&timeline.Timeline{Step: 1, OnSeek: func(v float64) { seeks = append(seeks, v) }})
		w.SetView(0, 100)

		ctx := coretest.Bind(w)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(401, 80), 401, 80, true)
		require.NoError(t, drawErr)
		ctx.Press(101, 5, 0)
		ctx.Motion(300, 5, 0)
		ctx.Release(307, 5, 0)
		require.Equal(t, []float64{25, 75, 77}, seeks)
		ctx.Wheel(100, 5, 1, input.Ctrl)

		a, b := w.View()

		require.InDelta(t, 5.0, a, 0)
		require.InDelta(t, 85.0, b, 0)
		ctx.Wheel(100, 5, -1, input.Ctrl)

		a, b = w.View()
		require.InDelta(t, 0.0, a, 0)
		require.InDelta(t, 100.0, b, 0)
		ctx.Wheel(100, 5, -1, input.Shift)

		a, b = w.View()

		require.InDelta(t, 10.0, a, 0)
		require.InDelta(t, 110.0, b, 0)
		ctx.Scroll(100, 5, -1, 0, 0)

		a, b = w.View()
		require.InDelta(t, 0.0, a, 0)
		require.InDelta(t, 100.0, b, 0)
	})
	t.Run("child input and replacement", func(t *testing.T) {
		clicks := 0
		b := rasm.Init(&button.Button{String: "clip", OnClick: func() { clicks++ }})
		w := rasm.Init(&timeline.Timeline{})
		w.SetEvents([]timeline.Event{{Start: 0.25, Duration: 0.5, Child: b}})

		ctx := coretest.Bind(w)

		defer ctx.Free()

		frame := gpu.NewRaster(401, 80)
		_, drawErr := ctx.Render(frame, 401, 80, true)
		require.NoError(t, drawErr)
		require.Equal(t, 100, b.X)
		require.Equal(t, 200, b.W)
		ctx.Press(200, 50, 0)
		ctx.Release(200, 50, 0)
		require.Equal(t, 1, clicks)

		w.SetView(1, 2)

		_, drawErr = ctx.Render(frame, 401, 80, true)
		require.NoError(t, drawErr)
		require.Zero(t, b.W)
		require.False(t, b.Visible())
		w.SetView(0, 1)

		_, drawErr = ctx.Render(frame, 401, 80, true)
		require.NoError(t, drawErr)
		require.True(t, b.Visible())

		w.SetEvents(nil)
		require.Nil(t, b.Parent())
	})
	t.Run("detached child no longer intercepts selection", func(t *testing.T) {
		b := rasm.Init(&button.Button{String: "clip"})
		w := rasm.Init(&timeline.Timeline{})
		w.SetEvents([]timeline.Event{{Duration: 1}, {Duration: 1, Child: b}})

		ctx := coretest.Bind(w)

		defer ctx.Free()

		frame := gpu.NewRaster(401, 80)
		_, drawErr := ctx.Render(frame, 401, 80, true)
		require.NoError(t, drawErr)
		w.Remove(b)

		_, drawErr = ctx.Render(frame, 401, 80, true)
		require.NoError(t, drawErr)
		ctx.Press(200, 50, 0)
		ctx.Release(200, 50, 0)
		require.Zero(t, w.Selected())
	})
}
