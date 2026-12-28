// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/timeline"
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

type transport struct {
	base    http.RoundTripper
	traffic *atomic.Pointer[inbox]
}

type network struct {
	sequence       uint64
	changed        bool
	inbox          *inbox
	records, shown []request
	filter         string
	errorsOnly     bool
	rows           *list.List
	chart          *timeline.Timeline
	origin         time.Time
	info, detail   *text.Text
}

func (t *transport) CloseIdleConnections() {
	if c, ok := t.base.(interface{ CloseIdleConnections() }); ok {
		c.CloseIdleConnections()
	}
}

func (t *transport) RoundTrip(r *http.Request) (*http.Response, error) {
	in := t.traffic.Load()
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

	events := make([]timeline.Event, len(n.shown))
	for j, r := range n.shown {
		e := timeline.Event{
			Start:    r.started.Sub(origin).Seconds(),
			Duration: r.elapsed.Seconds(),
			Track:    j,
			Label:    r.method + " " + r.url,
		}
		if r.status == 0 || r.status >= 400 {
			e.BackgroundColor = colors.RGBA([4]uint8{184, 65, 52, 255})
		}

		events[j] = e
		end = max(end, e.Start+e.Duration)
	}

	n.chart.SetEvents(events)
	n.chart.SetView(0, end)
}
