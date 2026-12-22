// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"
	"time"
	"weak"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/list"
)

type eventRecord struct {
	at           time.Duration
	kind, target string
	node         weak.Pointer[rasm.Base]
}

type events struct {
	changed              bool
	records, shown       []eventRecord
	paused, selectedOnly bool
	filter               string
	rows                 *list.List
	info                 *label.Label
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
