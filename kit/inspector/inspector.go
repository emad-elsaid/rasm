// SPDX-License-Identifier: GPL-3.0-or-later

// Package inspector provides in-process developer tools for a running widget tree.
package inspector

import (
	"fmt"
	"strings"
	"time"
	"weak"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/badge"
	"github.com/emad-elsaid/bui-go/kit/widgets/box"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/tabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
)

const (
	elementsTab = iota
	consoleTab
	eventsTab
	performanceTab
	memoryTab
	renderingTab
	accessibilityTab
	networkTab
)

// Stats describes one render pass; elapsed time ends at raster submission.
type Stats struct {
	Elapsed, Layout, Paint, Submit time.Duration
	Layouts, Draws, Pixels         int
	Regions                        []kit.Rect
}

type span struct {
	phase kit.Phase
	start time.Time
}

// Inspector owns a tools panel mounted separately from its observed context.
type Inspector struct {
	Panel                     *column.Column
	Selected                  *kit.Base
	Last                      Stats
	Strict                    bool
	ctx                       *kit.Context
	trace                     kit.Trace
	stack                     []span
	clips                     map[*kit.Base][4]int
	dirty                     bool
	start                     time.Time
	tabs                      *tabs.Tabs
	picker                    *toggle.Toggle
	target, status, selection *label.Label
	elements
	overlay
	events events
	performance
	memory
	accessibility
	console
	network network
}

// Attach reserves the target trace slot; mount Panel separately and call Refresh on the UI goroutine.
func Attach(ctx *kit.Context) *Inspector {
	if ctx.Trace != nil {
		panic("inspector: trace already installed")
	}
	i := &Inspector{ctx: ctx, start: time.Now(), clips: make(map[*kit.Base][4]int)}
	i.trace = kit.Trace{Phase: i.phase, Region: i.region, Draw: i.draw, Event: i.event, Overlay: i.drawOverlay}
	i.picker = toggle.New("Pick widget", false, toggle.Opt{
		Fixed: true, Icon: "EYEDROPPER", Desc: "Select a widget in the application (Ctrl+Shift+C)", OnChange: i.pick,
	})
	i.target = label.New("", label.Opt{Muted: true, Align: kit.AlignRight, Fixed: true})
	i.status = label.New("", label.Opt{Muted: true, Icon: "TIME"})
	i.selection = label.New("", label.Opt{Bold: true})
	i.tabs = tabs.New([]tabs.Tab{
		{Title: "Elements", Page: i.elementsPage()},
		{Title: "Console", Page: i.consolePage()},
		{Title: "Events", Page: i.eventsPage()},
		{Title: "Performance", Page: i.performancePage()},
		{Title: "Memory", Page: i.memoryPage()},
		{Title: "Rendering", Page: i.renderingPage()},
		{Title: "Accessibility", Page: i.accessibilityPage()},
		{Title: "Network", Page: i.networkPage()},
	}, tabs.Opt{Fill: true, OnChange: func(int) { i.dirty = true }})
	i.Panel = column.New(column.Opt{Padding: 6, Spacing: new(6)},
		box.New(box.Opt{Padding: 7}, row.New(
			row.Opt{Spacing: new(12)},
			i.picker,
			i.selection,
			i.target,
			badge.New(
				"Attached",
				badge.Opt{Fixed: true, Color: &kit.Color{0.08, 0.38, 0.3, 1}, TextColor: &kit.Color{1, 1, 1, 1}},
			),
		)),
		i.tabs, row.New(row.Opt{Padding: 3}, i.status))

	i.Panel.SetEvents(true)
	kit.On(i.Panel, kit.Handlers{Key: i.panelKey})
	ctx.Trace = &i.trace
	i.Refresh()

	return i
}

// Close removes the diagnostics and repaints the target without the overlay.
func (i *Inspector) Close() {
	if i.ctx.Trace == &i.trace {
		i.ctx.Trace = nil
	}
	if i.highlight != nil || i.outlines || i.damage {
		i.repaint()
	}
}

// Refresh reconciles the widget tree and updates the active tool after dispatch.
func (i *Inspector) Refresh() {
	i.dirty = false
	i.clearFlashes(time.Now())
	i.syncTree()
	if i.picked != nil {
		i.reveal(i.picked)
		i.picked = nil
	}
	i.syncHighlight()
	c := i.ctx
	renderer := "headless"
	if w, ok := c.Host.(kit.HostWindow); ok {
		renderer = w.RendererName()
	}
	setLabel(i.target, fmt.Sprintf("%s    %d × %d    %.0f%%", renderer, c.WinW, c.WinH, c.Scale()*100))
	setLabel(i.selection, i.selectionText())
	setLabel(i.status, fmt.Sprintf(
		"%s    ·    %d draws    ·    %d px    ·    %d widgets         Focus: %s     Grab: %s     Hover: %s",
		i.Last.Elapsed.Round(time.Microsecond),
		i.Last.Draws,
		i.Last.Pixels,
		len(i.nodes),
		name(c.Focus),
		name(c.Grab),
		name(c.Hover),
	))

	switch i.tabs.Current {
	case elementsTab:
		i.updateProperties()
	case eventsTab:
		if i.events.changed || i.events.selectedOnly {
			i.updateEvents()
		}
	case performanceTab:
		if i.changed {
			i.updatePerformance()
		}
	case memoryTab:
		i.updateMemory()
	case renderingTab:
		i.updateRendering()
	case accessibilityTab:
		i.updateAccessibility()
	case networkTab:
		if i.network.changed {
			i.updateNetwork()
		}
	}
}

func (i *Inspector) phase(p kit.Phase, begin bool) {
	if begin {
		if i.Strict && len(i.stack) > 0 && (p == kit.PhaseFrame || i.stack[len(i.stack)-1].phase == kit.PhasePaint) {
			panic("inspector: reentrant " + string(p))
		}
		if p == kit.PhaseFrame && len(i.stack) == 0 {
			i.Last = Stats{Regions: i.Last.Regions[:0]}
			clear(i.clips)
		}
		if p == kit.PhaseLayout {
			i.Last.Layouts++
		}
		i.stack = append(i.stack, span{p, time.Now()})

		return
	}
	last := len(i.stack) - 1
	elapsed := time.Since(i.stack[last].start)
	i.stack = i.stack[:last]
	i.dirty = true

	switch p {
	case kit.PhaseFrame:
		i.Last.Elapsed = elapsed
		if last == 0 && !i.paused && !i.clearing && len(i.Last.Regions) > 0 {
			i.recordFrame()
		}
		i.clearing = false
	case kit.PhaseLayout:
		i.Last.Layout += elapsed
	case kit.PhasePaint:
		i.Last.Paint += elapsed
	case kit.PhaseSubmit:
		i.Last.Submit += elapsed
	}
}

func (i *Inspector) region(r kit.Rect) {
	i.Last.Regions = append(i.Last.Regions, r)
	i.Last.Pixels += r.W() * r.H()
}

func (i *Inspector) draw(n *kit.Base, clip [4]int) {
	i.Last.Draws++
	i.clips[n] = clip
}

func (i *Inspector) event(n *kit.Base, e kit.Event) {
	i.dirty = true
	if i.events.paused {
		return
	}
	kind := strings.TrimPrefix(fmt.Sprintf("%T", e), "kit.")
	switch e.(type) {
	case kit.PointerEvent, kit.RawEvent:
		names := [...]string{
			kit.EvPress:        "Press",
			kit.EvRelease:      "Release",
			kit.EvDouble:       "Double",
			kit.EvMotion:       "Motion",
			kit.EvEnter:        "Enter",
			kit.EvLeave:        "Leave",
			kit.EvContextClick: "ContextClick",
			kit.EvCall:         "Call",
			kit.EvBrowse:       "Browse",
			kit.EvView:         "View",
			kit.EvScroll:       "Scroll",
			kit.EvConfigure:    "Configure",
			kit.EvArea:         "Area",
			kit.EvResize:       "Resize",
			kit.EvA11yTree:     "A11yTree",
			kit.EvA11yAction:   "A11yAction",
		}
		if k := e.EventKind(); uint(k) < uint(len(names)) && names[k] != "" {
			kind = names[k]
		}
	}
	target := name(n)
	if n != nil {
		target = caption(n)
	}
	entry := eventRecord{time.Since(i.start), kind, target, weak.Make(n)}
	i.events.records = appendBounded(i.events.records, entry, 500)
	i.events.changed = true
}

func appendBounded[T any](items []T, item T, limit int) []T {
	if len(items) == limit {
		copy(items, items[1:])
		items = items[:limit-1]
	}

	return append(items, item)
}

func name(n *kit.Base) string {
	if n == nil {
		return "—"
	}
	if n.Meta.Name == "" {
		return fmt.Sprintf("%T", n.Widget)
	}

	return n.Meta.Name
}

func setLabel(l *label.Label, s string) {
	if l.Text != s {
		l.SetText(s)
	}
}

func action(title string, fn func()) *button.Button {
	icon := ""

	switch {
	case strings.HasPrefix(title, "Copy"):
		icon = "COPYDOWN"
	case title == "Clear":
		icon = "X"
	case strings.HasPrefix(title, "Reset"):
		icon = "LOOP_BACK"
	case title == "Run":
		icon = "PLAY"
	}

	return button.New(title, button.Opt{Fixed: true, Icon: icon, OnClick: fn})
}
