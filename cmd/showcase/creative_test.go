// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/grapheditor"
	"github.com/emad-elsaid/bui-go/kit/widgets/tabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/timeline"
	"github.com/stretchr/testify/require"
)

func TestDemo_CreativePage(t *testing.T) {
	d := &demo{app: app.NewAppWith("Creative", [2]int{1180, 840}, app.AppOpts{})}
	t.Cleanup(d.app.Close)
	d.setupTabs(14)
	creative := d.tabs.Kids[d.tabs.Current].Widget.(*tabs.Tabs)
	find := func(name string) *kit.Base {
		n := kit.FindWidget(creative, func(n *kit.Base) bool { return n.Type() == name })
		require.NotNil(t, n, name)
		require.Positive(t, n.W, name)
		require.Positive(t, n.H, name)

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
			find(name)
		}
		if i == 2 {
			show := kit.FindWidget(creative, func(n *kit.Base) bool {
				b, ok := n.Widget.(*button.Button)

				return ok && b.Text == "Show notification"
			})
			require.NotNil(t, show)
			d.app.Ctx.Press(show.X+5, show.Y+5, 0)
			d.app.Ctx.Release(show.X+5, show.Y+5, 0)
			d.app.RenderRaster(0, 0, false)
			require.True(t, find("toast").Visible())
		}
	}

	creative.Select(0)
	d.app.RenderRaster(0, 0, true)
	s := find("rangeslider")
	x, y := s.X+s.W/4, s.Y+s.H*3/4
	d.app.Ctx.Press(x, y, 0)
	d.app.Ctx.Release(x, y, 0)
	start, end := find("timeline").Widget.(*timeline.Timeline).View()
	lo, hi := find("grapheditor").Widget.(*grapheditor.GraphEditor).View()
	require.InDelta(t, 30, start, 1)
	require.Equal(t, start, lo.Time)
	require.Equal(t, end, hi.Time)
}
