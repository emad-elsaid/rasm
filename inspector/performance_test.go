// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestInspector_PerformancePage(t *testing.T) {
	ctx := coretest.Bind(rasm.Init(&column.Column{}))
	defer ctx.Free()

	i := Attach(ctx)

	defer i.Close()

	panel := coretest.Bind(i.Panel)

	defer panel.Free()

	i.tabs.Select(3)

	for _, s := range []Stats{
		{Elapsed: 20 * time.Millisecond, Draws: 2},
		{Elapsed: 2 * time.Millisecond, Draws: 10},
		{Elapsed: 10 * time.Millisecond, Draws: 3},
	} {
		i.Last = s
		i.recordFrame()
	}

	i.Refresh()

	dst := gpu.NewRaster(1040, 720)
	_, drawErr := panel.Render(dst, 1040, 720, true)
	require.NoError(t, drawErr)

	p := &i.performance
	rows := p.rows
	first := func() string { return rows.Row(0).cell(0) }
	require.Equal(t, "#3", first())
	require.Equal(t, "10.000", rows.Row(0).cell(1))

	t.Run("double clicking a measurement never opens a rename field", func(t *testing.T) {
		for range 2 {
			panel.Press(rows.Box().X+40, rows.RowY(0)+6, 0)
			panel.Release(rows.Box().X+40, rows.RowY(0)+6, 0)
		}

		_, editable := any(rows).(interface{ BeginRename(row int) })
		require.False(t, editable)

		require.Equal(t, 2, rows.Selected())
	})

	t.Run("header sorts durations numerically without reordering timeline", func(t *testing.T) {
		x, y := rows.Box().X+rows.Box().W*3/16, rows.Box().Y+rows.HeaderHeight()/2
		panel.Press(x, y, 0)
		panel.Release(x, y, 0)
		require.Contains(t, first(), "Slow")
		panel.Press(x, y, 0)
		panel.Release(x, y, 0)
		require.Equal(t, "#2", first())
		require.Equal(t, 20*time.Millisecond, p.samples[0].Elapsed)

		panel.Press(p.chart.Box().X+5, p.chart.Box().Y+5, 0)
		panel.Release(p.chart.Box().X+5, p.chart.Box().Y+5, 0)
		require.Same(t, rows.Row(2), p.selected)
	})
	t.Run("minimum follows selected metric and persists during recording", func(t *testing.T) {
		rows.SortBy(1, false)
		p.minimum.SetValue(5)
		require.Equal(t, 2, rows.Len())
		p.metric.SetValue(5)
		require.Equal(t, 1, rows.Len())
		require.Equal(t, "#2", first())

		i.Last = Stats{Elapsed: time.Millisecond, Draws: 6}
		i.recordFrame()
		i.Refresh()

		require.Equal(t, 2, rows.Len())
		require.Equal(t, "#4", first())
	})
}
