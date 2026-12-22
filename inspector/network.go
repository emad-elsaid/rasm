// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	tl "github.com/emad-elsaid/rasm/widgets/timeline"
)

type request struct {
	id                          uint64
	method, url, protocol, mime string
	status                      int
	size                        int64
	elapsed                     time.Duration
	started                     time.Time
}

type inbox struct {
	pending chan request
	dropped atomic.Uint64
}

type traffic struct {
	current atomic.Pointer[inbox]
}

type transport struct {
	base    http.RoundTripper
	traffic *traffic
}

// Transport wraps a client's transport to record response metadata while open; nil uses http.DefaultTransport.
func (w *Window) Transport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}

	return &transport{base, w.traffic}
}

func (t *transport) CloseIdleConnections() {
	if c, ok := t.base.(interface{ CloseIdleConnections() }); ok {
		c.CloseIdleConnections()
	}
}

func (t *transport) RoundTrip(r *http.Request) (*http.Response, error) {
	in := t.traffic.current.Load()
	if in == nil {
		return t.base.RoundTrip(r)
	}

	q := request{method: r.Method, url: r.URL.Scheme + "://" + r.URL.Host + r.URL.EscapedPath(), size: -1}

	q.started = time.Now()

	resp, err := t.base.RoundTrip(r)

	q.elapsed = time.Since(q.started)

	if resp != nil {
		q.protocol = resp.Proto
		q.status = resp.StatusCode
		q.size = resp.ContentLength
		q.mime = resp.Header.Get("Content-Type")
	}

	select {
	case in.pending <- q:
	default:
		in.dropped.Add(1)
	}

	return resp, err
}

type network struct {
	sequence       uint64
	changed        bool
	inbox          *inbox
	records, shown []request
	filter         string
	errorsOnly     bool
	rows           *list.List
	chart          *tl.Timeline
	origin         time.Time
	info, detail   *label.Label
}

func (i *Inspector) networkPage() rasm.Widget {
	n := &i.network

	n.changed = true
	n.inbox = &inbox{pending: make(chan request, 256)}
	n.info = label.New("", label.Opt{Muted: true})
	n.detail = label.New("", label.Opt{})
	n.rows = list.New(nil, -1, list.Opt{Rows: 5, Fill: true, OnChange: i.requestDetail})
	n.rows.NoRename = true
	n.rows.NoUndo = true
	n.chart = tl.New(tl.Opt{
		Rows:    5,
		OnRange: n.summary,
		Format: func(seconds float64) string {
			return time.Duration(seconds * float64(time.Second)).Round(time.Microsecond).String()
		},
		OnSelect: func(index int) {
			n.rows.SetValue(float64(index))
			n.rows.ScrollIntoView()
		},
	})

	filter := text.New(
		"",
		"",
		text.Opt{Live: true, Placeholder: "Filter URL, method or status", OnChange: func(s string) {
			n.filter = strings.ToLower(s)

			i.updateNetwork()
		}},
	)
	failures := checkbox.New("Errors only", false, checkbox.Opt{Fixed: true, OnChange: func(on bool) {
		n.errorsOnly = on

		i.updateNetwork()
	}})
	clearLog := action("Clear", func() {
		for range len(n.inbox.pending) {
			<-n.inbox.pending
		}

		n.records = nil
		n.inbox.dropped.Store(0)
		i.updateNetwork()
	})

	return column.New(
		column.Opt{Padding: 8, Spacing: new(8)},
		row.New(
			row.Opt{},
			filter,
			failures,
			clearLog,
			action("Copy log", func() { i.copyText(strings.Join(n.rows.Items, "\n")) }),
		),
		n.info,
		n.chart,
		n.rows,
		n.detail,
	)
}

func (i *Inspector) drainRequests() {
	n := &i.network
	for range len(n.inbox.pending) {
		q := <-n.inbox.pending
		n.sequence++

		q.id = n.sequence
		n.records = appendBounded(n.records, q, 500)
		n.changed = true

		if i.tabs.Current == networkTab {
			i.dirty = true
		}
	}
}

func (i *Inspector) updateNetwork() {
	n := &i.network

	n.changed = false

	var selected uint64

	if j := int(n.rows.Value); j >= 0 && j < len(n.shown) {
		selected = n.shown[j].id
	}

	clear(n.shown)

	n.shown = n.shown[:0]

	var lines []string

	for _, r := range slices.Backward(n.records) {
		if n.errorsOnly && r.status > 0 && r.status < 400 {
			continue
		}

		status := strconv.Itoa(r.status)
		if r.status == 0 {
			status = "Failed"
		}

		line := fmt.Sprintf("%s     %s     %s     %s", status, r.method, r.elapsed.Round(time.Microsecond), r.url)
		if n.filter != "" && !strings.Contains(strings.ToLower(line), n.filter) {
			continue
		}

		n.shown = append(n.shown, r)
		lines = append(lines, line)
	}

	index := slices.IndexFunc(n.shown, func(q request) bool { return q.id == selected })
	setSelection(n.rows, lines, index)
	n.updateChart()
	n.summary(n.chart.Range())
	i.requestDetail(int(n.rows.Value))
}

func (n *network) summary(start, end float64) {
	detail := "Status / Method / Time to headers / URL"

	if end > start {
		count := 0

		for _, r := range n.shown {
			at := r.started.Sub(n.origin).Seconds()
			if at < end && at+r.elapsed.Seconds() > start {
				count++
			}
		}

		duration := time.Duration((end - start) * float64(time.Second))

		detail = fmt.Sprintf("Selection: %s · Overlapping requests: %d", duration.Round(time.Microsecond), count)
	}

	setLabel(n.info, fmt.Sprintf("%d of %d requests    ·    %d dropped    ·    %s",
		len(n.shown), len(n.records), n.inbox.dropped.Load(), detail))
}

func (n *network) updateChart() {
	var origin time.Time

	for _, r := range n.shown {
		if origin.IsZero() || r.started.Before(origin) {
			origin = r.started
		}
	}

	if !origin.Equal(n.origin) {
		n.origin = origin
		n.chart.ClearRange()
	}

	end := time.Microsecond.Seconds()

	events := make([]tl.Event, len(n.shown))
	for j, r := range n.shown {
		e := tl.Event{
			Start:    r.started.Sub(origin).Seconds(),
			Duration: r.elapsed.Seconds(),
			Track:    j,
			Label:    r.method + " " + r.url,
		}
		if r.status == 0 || r.status >= 400 {
			e.Color = [4]uint8{184, 65, 52, 255}
		}

		events[j] = e
		end = max(end, e.Start+e.Duration)
	}

	n.chart.SetEvents(events)
	n.chart.SetView(0, end)
}

func (i *Inspector) requestDetail(index int) {
	n := &i.network
	n.chart.Select(index)

	if index < 0 || index >= len(n.shown) {
		setLabel(n.detail, "Connect a Go HTTP client with client.Transport = tools.Transport(client.Transport)")

		if len(n.records) > 0 {
			setLabel(n.detail, "Select a request to inspect its details")
		}

		return
	}

	r := n.shown[index]
	size := "unknown length"

	if r.size >= 0 {
		size = fmt.Sprintf("%d bytes", r.size)
	}

	setLabel(n.detail, fmt.Sprintf("%s    %s    %s    %s", r.protocol, r.mime, size, r.url))
}
