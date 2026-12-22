// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"fmt"
	"runtime/metrics"
	"slices"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/row"
)

type memory struct {
	next                time.Time
	heap, cache, decode *label.Label
	census              *list.List
	baseline            map[string]int
}

func (i *Inspector) memoryPage() rasm.Widget {
	m := &i.memory

	m.heap = label.New("", label.Opt{})
	m.cache = label.New("", label.Opt{})
	m.decode = label.New("", label.Opt{})
	m.census = list.New(nil, -1, list.Opt{Rows: 5, Fill: true})
	m.census.NoRename = true

	return column.New(
		column.Opt{Padding: 10, Spacing: new(9)},
		box.New(
			box.Opt{Padding: 8},
			label.New("Go process    ·    sampled once per second", label.Opt{Bold: true, Icon: icons.Time()}),
			m.heap,
		),
		box.New(
			box.Opt{Padding: 8},
			label.New("Image cache", label.Opt{Bold: true, Icon: icons.ImageData()}),
			m.cache,
			m.decode,
		),
		row.New(row.Opt{}, label.New("Widget counts by type", label.Opt{Bold: true}),
			action("Set baseline", func() {
				m.baseline = i.counts()
				i.sampleMemory()
			}),
			action("Reset", func() {
				m.baseline = nil

				i.sampleMemory()
			}),
			action("Copy counts", func() { i.copyText(strings.Join(m.census.Items, "\n")) })),
		m.census,
	)
}

func (i *Inspector) memoryDue() bool {
	return i.tabs.Current == memoryTab && time.Now().After(i.next)
}

func (i *Inspector) updateMemory() {
	if i.memoryDue() {
		i.sampleMemory()
	}
}

func (i *Inspector) counts() map[string]int {
	counts := map[string]int{}
	for _, n := range i.nodes {
		counts[name(n)]++
	}

	return counts
}

func (i *Inspector) sampleMemory() {
	m := &i.memory

	m.next = time.Now().Add(time.Second)

	s := []metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/gc/heap/objects:objects"},
		{Name: "/gc/cycles/total:gc-cycles"},
		{Name: "/sched/goroutines:goroutines"},
	}
	metrics.Read(s)

	const mb = 1024 * 1024

	setLabel(m.heap, fmt.Sprintf("Heap %.2f MiB     %d objects     %d collections     %d goroutines",
		float64(s[0].Value.Uint64())/mb, s[1].Value.Uint64(), s[2].Value.Uint64(), s[3].Value.Uint64()))

	c := i.ctx.ImageCache().Stats()
	setLabel(m.cache, fmt.Sprintf("%.2f MiB used     %.2f MiB budget     %d entries     %d pending",
		float64(c.Bytes)/mb, float64(c.Budget)/mb, c.Entries, c.Pending))
	setLabel(m.decode, fmt.Sprintf("Decoded %d in %s     Failed %d     Cancelled %d     Evicted %d",
		c.Decoded, c.DecodeTime.Round(time.Millisecond), c.Failed, c.Cancelled, c.Evicted))

	counts := i.counts()
	for key := range m.baseline {
		counts[key] += 0
	}

	lines := make([]string, 0, len(counts))

	for k, v := range counts {
		line := fmt.Sprintf("%s      %d", k, v)
		if m.baseline != nil {
			line += fmt.Sprintf("      (%+d)", v-m.baseline[k])
		}

		lines = append(lines, line)
	}

	slices.Sort(lines)
	setRows(m.census, lines)
}
