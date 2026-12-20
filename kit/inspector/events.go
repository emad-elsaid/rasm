// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"weak"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
)

type eventRecord struct {
	at           time.Duration
	kind, target string
	node         weak.Pointer[kit.Base]
}

type events struct {
	changed              bool
	records, shown       []eventRecord
	paused, selectedOnly bool
	filter               string
	rows                 *list.List
	info                 *label.Label
}

func (i *Inspector) eventsPage() kit.Widget {
	e := &i.events
	e.changed = true
	e.rows = list.New(nil, 0, list.Opt{Rows: 5, Fill: true, Events: true, OnChange: func(index int) {
		if c := i.Panel.Ctx(); c != nil && c.Grab == nil && index >= 0 && index < len(e.shown) {
			i.reveal(e.shown[index].node.Value())
		}
	}})
	e.rows.NoUndo = true
	e.rows.NoRename = true
	kit.On(e.rows, kit.Handlers{Release: func(_ kit.Widget, _, button, x, y int) {
		index := e.rows.RowAt(e.rows.Y + y)
		if button != 1 || !e.rows.Contains(e.rows.X+x, e.rows.Y+y) {
			return
		}
		if index >= 0 && index < len(e.shown) && index == int(e.rows.Value) &&
			index == e.rows.RowAt(e.rows.Ctx().PressY) {
			i.reveal(e.shown[index].node.Value())
		}
	}})
	e.info = label.New("", label.Opt{Muted: true})
	filter := text.New("", "", text.Opt{Placeholder: "Filter events or targets", Live: true, OnChange: func(s string) {
		e.filter = strings.ToLower(s)
		i.updateEvents()
	}})

	return column.New(column.Opt{Padding: 8, Spacing: new(8)},
		row.New(
			row.Opt{},
			toggle.New("Pause", false, toggle.Opt{Fixed: true, OnChange: func(on bool) { e.paused = on }}),
			action("Clear", func() {
				e.records = nil
				i.updateEvents()
			}),
			filter,
			checkbox.New(
				"Selection only",
				false,
				checkbox.Opt{Fixed: true, OnChange: func(on bool) {
					e.selectedOnly = on
					i.updateEvents()
				}},
			),
			action("Copy log", func() { i.copyText(strings.Join(e.rows.Items, "\n")) }),
		),
		e.info, e.rows)
}

func (i *Inspector) updateEvents() {
	e := &i.events
	if c := e.rows.Ctx(); c != nil && c.Grab == &e.rows.Base {
		i.dirty = true

		return
	}
	e.changed = false
	clear(e.shown)
	e.shown = e.shown[:0]
	var lines []string

	for _, r := range slices.Backward(e.records) {
		if e.selectedOnly && (i.Selected == nil || r.node.Value() != i.Selected) {
			continue
		}
		if e.filter != "" && !strings.Contains(strings.ToLower(r.kind+" "+r.target), e.filter) {
			continue
		}
		lines = append(lines, fmt.Sprintf("+%8.3f s       %s      →      %s", r.at.Seconds(), r.kind, r.target))
		e.shown = append(e.shown, r)
	}
	setSelection(e.rows, lines, -1)
	setLabel(
		e.info,
		fmt.Sprintf(
			"%d of %d events    ·    Newest first    ·    Select an event to inspect its target",
			len(lines),
			len(e.records),
		),
	)
}

func setRows(l *list.List, rows []string) {
	if !slices.Equal(l.Items, rows) {
		l.SetItems(rows)
		l.SetValueSilent(0)
	}
}

func setSelection(l *list.List, rows []string, index int) {
	if !slices.Equal(l.Items, rows) {
		l.SetItems(rows)
	}
	if index < 0 {
		l.ClearSelection()
	} else {
		l.SetValueSilent(float64(index))
	}
}
