// SPDX-License-Identifier: GPL-3.0-or-later

package timeline_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/timeline"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("horizontal scroll repaints without a full frame", func(t *testing.T) {
		w := timeline.New(timeline.Opt{})
		w.SetEvents([]timeline.Event{{Start: 0.5, Duration: 0.1, Color: [4]uint8{200, 20, 20, 255}}})
		ctx := coretest.Bind(w)
		defer ctx.Free()
		frame := gpu.NewRaster(401, 80)
		ctx.Render(frame, 401, 80, true)
		before := frame.Pixels()[50*401+170]
		ctx.ScrollPx(200, 50, 40, 0, 0)
		ctx.Render(frame, 401, 80, false)
		require.NotEqual(t, before, frame.Pixels()[50*401+170])
	})
	t.Run("points over intervals and track scrolling", func(t *testing.T) {
		var picks []int
		w := timeline.New(timeline.Opt{OnSelect: func(i int) { picks = append(picks, i) }})
		w.SetView(-5, 5)
		w.SetEvents([]timeline.Event{{Start: -10, Duration: 12}, {Start: 0}, {Start: 0, Track: 1}})
		ctx := coretest.Bind(w)
		defer ctx.Free()
		frame := gpu.NewRaster(401, 80)
		ctx.Render(frame, 401, 80, true)
		click := func(x int) {
			ctx.Press(x, 50, 0)
			ctx.Release(x, 50, 0)
		}
		click(80)
		click(200)
		ctx.Wheel(200, 50, -1, 0)
		ctx.Render(frame, 401, 80, true)
		click(200)
		require.Equal(t, []int{0, 1, 2}, picks)
		require.Equal(t, 2, w.Selected())
	})
	t.Run("snap scrub and pointer anchored zoom", func(t *testing.T) {
		var seeks []float64
		w := timeline.New(timeline.Opt{Step: 1, OnSeek: func(v float64) { seeks = append(seeks, v) }})
		w.SetView(0, 100)
		ctx := coretest.Bind(w)
		defer ctx.Free()
		ctx.Render(gpu.NewRaster(401, 80), 401, 80, true)
		ctx.Press(101, 5, 0)
		ctx.Motion(307, 5, 0)
		ctx.Release(307, 5, 0)
		require.Equal(t, []float64{25, 77}, seeks)
		ctx.Wheel(100, 5, 1, kit.Ctrl)
		a, b := w.View()
		require.Equal(t, 5.0, a)
		require.Equal(t, 85.0, b)
		ctx.Wheel(100, 5, -1, kit.Ctrl)
		a, b = w.View()
		require.Equal(t, 0.0, a)
		require.Equal(t, 100.0, b)
		ctx.Wheel(100, 5, -1, kit.Shift)
		a, b = w.View()
		require.Equal(t, 10.0, a)
		require.Equal(t, 110.0, b)
		ctx.Scroll(100, 5, -1, 0, 0)
		a, b = w.View()
		require.Equal(t, 0.0, a)
		require.Equal(t, 100.0, b)
	})
	t.Run("child input and replacement", func(t *testing.T) {
		clicks := 0
		b := button.New("clip", button.Opt{OnClick: func() { clicks++ }})
		w := timeline.New(timeline.Opt{})
		w.SetEvents([]timeline.Event{{Start: 0.25, Duration: 0.5, Child: b}})
		ctx := coretest.Bind(w)
		defer ctx.Free()
		frame := gpu.NewRaster(401, 80)
		ctx.Render(frame, 401, 80, true)
		require.Equal(t, 100, b.X)
		require.Equal(t, 200, b.W)
		ctx.Press(200, 50, 0)
		ctx.Release(200, 50, 0)
		require.Equal(t, 1, clicks)
		w.SetView(1, 2)
		ctx.Render(frame, 401, 80, true)
		require.Zero(t, b.W)
		require.False(t, b.Visible())
		w.SetView(0, 1)
		ctx.Render(frame, 401, 80, true)
		require.True(t, b.Visible())
		w.SetEvents(nil)
		require.Nil(t, b.Parent)
	})
	t.Run("detached child no longer intercepts selection", func(t *testing.T) {
		b := button.New("clip", button.Opt{})
		w := timeline.New(timeline.Opt{})
		w.SetEvents([]timeline.Event{{Duration: 1}, {Duration: 1, Child: b}})
		ctx := coretest.Bind(w)
		defer ctx.Free()
		frame := gpu.NewRaster(401, 80)
		ctx.Render(frame, 401, 80, true)
		w.Remove(b)
		ctx.Render(frame, 401, 80, true)
		ctx.Press(200, 50, 0)
		ctx.Release(200, 50, 0)
		require.Zero(t, w.Selected())
	})
}
