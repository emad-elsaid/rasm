// SPDX-License-Identifier: GPL-3.0-or-later

// Package logview displays filterable, append-only logs with ANSI colors.
package logview

import (
	"strings"

	"github.com/emad-elsaid/rasm"
)

// LogView follows new matches until the user scrolls away from the bottom.
type LogView struct {
	rasm.Base
	lines         []line
	matches       []int
	filter        string
	height, first int
	follow        bool
	limit         int
}

// New creates an empty log following its last visible line.
func New(o Opt) *LogView {
	w := &LogView{height: o.Rows, filter: strings.ToLower(o.Filter), follow: true, limit: o.Limit}
	rasm.InitBase(w)
	o.Apply(w)

	if w.height <= 0 {
		w.height = 10
	}

	return w
}

// WidgetInfo exposes a scrollable log to accessibility clients.
func (*LogView) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "logview", A11yRole: rasm.RoleLog, Flags: rasm.ClsInteractive}
}

// Append adds complete records on the UI goroutine, splitting embedded LF or CRLF.
func (w *LogView) Append(records ...string) {
	w.Stale()

	for _, record := range records {
		for text := range strings.SplitSeq(strings.TrimSuffix(record, "\n"), "\n") {
			w.lines = append(w.lines, parseLine(strings.TrimSuffix(text, "\r")))
			w.index(len(w.lines) - 1)
		}
	}

	if drop := len(w.lines) - w.limit; w.limit > 0 && drop > 0 {
		clear(w.lines[:drop])

		w.lines = w.lines[drop:]
		for len(w.matches) > 0 && w.matches[0] < drop {
			w.matches = w.matches[1:]
			w.first = max(0, w.first-1)
		}

		for j := range w.matches {
			w.matches[j] -= drop
		}
	}

	rasm.Invalidate(w)
}

// Clear releases every record and resumes following with the same filter.
func (w *LogView) Clear() {
	w.Stale()

	w.lines = nil
	w.matches = nil
	w.first = 0
	w.follow = true
	rasm.Invalidate(w)
}

// SetFilter matches plain text case-insensitively and follows the newest match.
func (w *LogView) SetFilter(text string) {
	w.Stale()

	w.filter = strings.ToLower(text)
	w.matches = w.matches[:0]

	for i := range w.lines {
		w.index(i)
	}

	w.follow = true
	rasm.Invalidate(w)
}

// Len returns the number of matching records.
func (w *LogView) Len() int {
	return len(w.matches)
}

// Line returns plain text by zero-based filtered index, or false outside the log.
func (w *LogView) Line(i int) (string, bool) {
	if i < 0 || i >= w.Len() {
		return "", false
	}

	return w.lines[w.matches[i]].text, true
}

// Measure requests the configured row count.
func (w *LogView) Measure(rd *rasm.Renderer) (int, int) {
	return 20 * rd.Unit(), w.height * rd.Unit()
}

// Wheel scrolls by matching records and resumes following at the end.
func (w *LogView) Wheel(e *rasm.InputEvent) int {
	if rasm.EvShift(e) {
		return 0
	}

	end := w.position(rasm.RendererOf(w))
	next := rasm.ClampI(w.first-e.Delta, 0, end)

	if next == w.first {
		return 0
	}

	w.first = next
	w.follow = next == end
	rasm.Invalidate(w)

	return 1
}

// Draw paints only records intersecting the viewport.
func (w *LogView) Draw(rd *rasm.Renderer) {
	w.position(rd)
	rd.ClipPush(w.X, w.Y, w.W, w.H)

	defer rd.ClipPop()

	y := w.Y

	for _, i := range w.matches[w.first:] {
		if y >= w.Y+w.H {
			break
		}

		w.lines[i].draw(rd, rasm.R(w.X+rd.Pad(), y, w.W-rd.Pad(), rd.Unit()))

		y += rd.Unit()
	}
}

func (w *LogView) index(i int) {
	if w.filter == "" || strings.Contains(strings.ToLower(w.lines[i].text), w.filter) {
		w.matches = append(w.matches, i)
	}
}

func (w *LogView) position(rd *rasm.Renderer) int {
	end := max(0, w.Len()-max(1, w.H/rd.Unit()))
	if w.follow || w.first >= end {
		w.first = end
		w.follow = true
	}

	return end
}
