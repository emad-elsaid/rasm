// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

type responseTransport struct{ closed int }

func (r *responseTransport) CloseIdleConnections() {
	r.closed++
}

func (responseTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 201, Body: io.NopCloser(strings.NewReader("untouched"))}, nil
}

func TestWindow_Transport(t *testing.T) {
	ctx := coretest.Bind(column.New(column.Opt{}))
	defer ctx.Free()
	ctx.Render(gpu.NewRaster(200, 100), 200, 100, true)
	ctx.SetHost(&testWindow{open: true})
	child := &testWindow{}
	ctx.NewWindow = func(_ string, c *kit.Context, _, _ int) (kit.HostWindow, error) {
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
		resp, err := client.Get("https://user:secret@example.org/items?id=private")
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
	require.Equal(t, 201, record.status)
	t.Run("incoming requests preserve selected record", func(t *testing.T) {
		tools.view.tabs.Select(7)
		send()
		child.next()
		p := tools.panel
		p.Render(gpu.NewRaster(1040, 720), 1040, 720, true)
		rows := tools.view.network.rows
		p.Press(rows.X+10, rows.RowY(1)+5, 0)
		p.Release(rows.X+10, rows.RowY(1)+5, 0)
		require.Equal(t, 1, int(rows.Value))
		send()
		child.next()
		require.Equal(t, 2, int(rows.Value))
		chart := tools.view.network.chart
		require.Equal(t, 2, chart.Selected())
		p.Render(gpu.NewRaster(1040, 720), 1040, 720, true)
		x, y := chart.X+chart.W-2, chart.Y+chart.H/4
		p.Press(x, y, 0)
		p.Release(x, y, 0)
		require.Equal(t, 0, int(rows.Value))
	})
	t.Run("clear includes queued requests", func(t *testing.T) {
		send()
		tools.view.tabs.Select(7)
		p := tools.panel
		p.Render(gpu.NewRaster(1040, 720), 1040, 720, true)
		btn := tools.view.tabs.Kids[7].Kids[0].Kids[2]
		p.Press(btn.X+5, btn.Y+5, 0)
		p.Release(btn.X+5, btn.Y+5, 0)
		require.Empty(t, tools.view.network.records)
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
