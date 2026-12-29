// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

type responseTransport struct{ closed int }

func (r *responseTransport) CloseIdleConnections() {
	r.closed++
}

func (*responseTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader("untouched"))}, nil
}

func TestWindow_Transport(t *testing.T) {
	ctx := coretest.Bind(rasm.Init(&column.Column{}))
	defer ctx.Free()

	_, drawErr := ctx.Render(gpu.NewRaster(200, 100), 200, 100, true)
	require.NoError(t, drawErr)
	ctx.SetHost(&testWindow{open: true})

	child := &testWindow{}

	ctx.NewWindow = func(_ string, c *rasm.Context, _, _ int) (rasm.HostWindow, error) {
		c.SetHost(child)

		return child, nil
	}

	tools := New(ctx)
	base := &responseTransport{}
	client := &http.Client{Transport: tools.Transport(base)}

	t.Run("idle cleanup", func(t *testing.T) {
		client.CloseIdleConnections()
		require.Equal(t, 1, base.closed)
	})

	send := func() {
		req, err := http.NewRequestWithContext(
			t.Context(), http.MethodGet, "https://user:secret@example.org/items?id=private", nil,
		)
		require.NoError(t, err)

		resp, err := client.Do(req)
		require.NoError(t, err)

		defer func() { require.NoError(t, resp.Body.Close()) }()

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, "untouched", string(body))
	}
	send()
	require.NoError(t, tools.Show())
	send()
	child.next()
	require.Len(t, tools.view.network.records, 1)

	record := tools.view.network.records[0]
	require.Equal(t, "https://example.org/items", record.url)
	require.Equal(t, http.StatusCreated, record.status)

	t.Run("incoming requests preserve selected record", func(t *testing.T) {
		tools.view.tabs.Select(7)
		send()
		child.next()

		p := tools.panel
		_, drawErr := p.Render(gpu.NewRaster(1040, 720), 1040, 720, true)
		require.NoError(t, drawErr)

		rows := tools.view.network.rows
		p.Press(rows.Box().X+10, rows.RowY(1)+5, 0)
		p.Release(rows.Box().X+10, rows.RowY(1)+5, 0)

		require.Equal(t, 1, int(rows.ScalarValue()))
		send()
		child.next()
		require.Equal(t, 2, int(rows.ScalarValue()))

		chart := tools.view.network.chart
		require.Equal(t, 2, chart.Selected())

		_, drawErr = p.Render(gpu.NewRaster(1040, 720), 1040, 720, true)
		require.NoError(t, drawErr)

		x, y := chart.Box().X+chart.Box().W-2, chart.Box().Y+chart.Box().H/4
		p.Press(x, y, 0)
		p.Release(x, y, 0)
		require.Equal(t, 0, int(rows.ScalarValue()))

		for j := range tools.view.network.records {
			r := &tools.view.network.records[j]

			r.started = time.Unix(int64(j), 0)
			r.elapsed = time.Second
		}

		tools.view.updateNetwork()
		p.Press(chart.Box().X+chart.Box().W-1, chart.Box().Y+5, input.Shift)
		p.Motion(chart.Box().X+chart.Box().W*3/4, chart.Box().Y+5, input.Shift)

		tools.view.network.records = append(tools.view.network.records, request{
			id: 100, started: time.Unix(0, 0), elapsed: time.Second,
		})
		tools.view.updateNetwork()
		p.Motion(chart.Box().X+chart.Box().W/2, chart.Box().Y+5, input.Shift)
		p.Release(chart.Box().X+chart.Box().W/2, chart.Box().Y+5, input.Shift)
		require.Contains(t, tools.view.network.info.String, "Overlapping requests: 2")
		require.Equal(t, 1, chart.Selected())
	})
	t.Run("clear includes queued requests", func(t *testing.T) {
		send()
		tools.view.tabs.Select(7)

		p := tools.panel
		_, drawErr := p.Render(gpu.NewRaster(1040, 720), 1040, 720, true)
		require.NoError(t, drawErr)

		btn := tools.view.tabs.ChildBase(7).ChildBase(0).ChildBase(2)
		p.Press(btn.Box().X+5, btn.Box().Y+5, 0)
		p.Release(btn.Box().X+5, btn.Box().Y+5, 0)

		require.Empty(t, tools.view.network.records)
		require.NotContains(t, tools.view.network.info.String, "Selection:")

		start, end := tools.view.network.chart.Range()
		require.InDelta(t, start, end, 0)
		child.next()
		require.Empty(t, tools.view.network.records)
		send()
		child.next()
		require.Len(t, tools.view.network.records, 1)
	})
	tools.Close()
	send()
	require.NoError(t, tools.Show())
	child.next()
	require.Empty(t, tools.view.network.records)
}
