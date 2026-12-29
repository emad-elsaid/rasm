// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/grapheditor"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/stretchr/testify/require"
)

func TestDemo_CreativePage(t *testing.T) {
	d := &demo{}
	d.setupTabs(14, [2]int{1180, 840}, app.Opts{})
	t.Cleanup(d.app.Close)

	creative := rasm.As[*tabs.Tabs](d.tabs.Child(d.tabs.Current))
	require.NotNil(t, creative)

	find := func(t *testing.T, name string) *rasm.Base {
		t.Helper()

		n := coretest.FindWidget(creative, func(n *rasm.Base) bool { return n.Type() == name })
		require.NotNil(t, n, name)
		require.Positive(t, n.Box().W, name)
		require.Positive(t, n.Box().H, name)

		return n
	}

	for i, names := range [][]string{
		{"rangeslider", "timeline", "waveform", "grapheditor"},
		{"gizmo", "orientationcube", "xypad", "dial"},
		{"propertyinspector", "reorderable", "taginput"},
		{"zoomview", "breadcrumb", "vectorscope", "waveformmonitor"},
	} {
		creative.Select(i)
		d.app.RenderRaster(0, 0, true)

		for _, name := range names {
			find(t, name)
		}

		if i == 2 {
			show := coretest.FindWidget(creative, func(n *rasm.Base) bool {
				b, ok := n.Widget().(*button.Button)

				return ok && b.TextValue() == "Show notification"
			})
			require.NotNil(t, show)
			d.app.Ctx.Press(show.Box().X+5, show.Box().Y+5, 0)
			d.app.Ctx.Release(show.Box().X+5, show.Box().Y+5, 0)
			d.app.RenderRaster(0, 0, false)
			require.True(t, find(t, "toast").Visible())
		}
	}

	t.Run("Range slider synchronizes timeline and graph", func(t *testing.T) {
		creative.Select(0)
		d.app.RenderRaster(0, 0, true)

		s := find(t, "rangeslider")
		x, y := s.Box().X+s.Box().W/4, s.Box().Y+s.Box().H*3/4
		d.app.Ctx.Press(x, y, 0)
		d.app.Ctx.Release(x, y, 0)

		line := rasm.As[*timeline.Timeline](find(t, "timeline"))
		graph := rasm.As[*grapheditor.GraphEditor](find(t, "grapheditor"))
		require.NotNil(t, line)
		require.NotNil(t, graph)

		start, end := line.View()
		lo, hi := graph.View()

		require.InDelta(t, 30, start, 1)
		require.InDelta(t, start, lo.Time, 0)
		require.InDelta(t, end, hi.Time, 0)
	})
}
