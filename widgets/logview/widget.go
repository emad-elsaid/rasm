// SPDX-License-Identifier: GPL-3.0-or-later

// Package logview displays filterable, append-only logs with ANSI colors.
package logview

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// LogView follows new matches until the user scrolls away from the bottom.
type LogView struct {
	rasm.Base

	caption text.Text
	lines   []line
	matches []int
	Filter  string
	first   int
	visible int
	Rows    int
	follow  bool
	Limit   int
}

type line struct {
	text  string
	spans []span
}

type span struct {
	start int
	color color.NRGBA
	bold  bool
}

// Init binds the logview at its final address.
func (w *LogView) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.caption.Meta.SetDecorative()

	if w.Rows <= 0 {
		w.Rows = 10
	}

	w.Filter = strings.ToLower(w.Filter)
	w.follow = true
}

// ChildCount reports the number of inline controls.
func (*LogView) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *LogView) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.caption
	}

	return nil
}

// Metadata exposes a scrollable log to accessibility clients.
func (*LogView) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "logview", A11yRole: a11y.RoleLog, Flags: rasm.FlagInteractive}
}

// Append adds complete records on the UI goroutine, splitting embedded LF or CRLF.
func (w *LogView) Append(records ...string) {
	w.Stale()

	for _, record := range records {
		for line := range strings.SplitSeq(strings.TrimSuffix(record, "\n"), "\n") {
			w.lines = append(w.lines, parseLine(strings.TrimSuffix(line, "\r")))
			w.index(len(w.lines) - 1)
		}
	}

	if drop := len(w.lines) - w.Limit; w.Limit > 0 && drop > 0 {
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

	w.position()
	w.Invalidate()
}

// Clear releases every record and resumes following with the same filter.
func (w *LogView) Clear() {
	w.Stale()

	w.lines = nil
	w.matches = nil
	w.first = 0
	w.follow = true
	w.Invalidate()
}

// SetFilter matches plain text case-insensitively and follows the newest match.
func (w *LogView) SetFilter(query string) {
	w.Stale()

	w.Filter = strings.ToLower(query)
	w.matches = w.matches[:0]

	for i := range w.lines {
		w.index(i)
	}

	w.follow = true
	w.position()
	w.Invalidate()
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

// Layout requests the configured row count.
func (w *LogView) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 20 * rd.LayoutUnit(), float32(w.Rows) * rd.RowHeight()
}

// Placed updates the scroll position for the final viewport.
func (w *LogView) Placed(rd *rasm.Renderer) {
	w.visible = w.H / scalar.IRound(rd.RowHeight())
	w.position()
}

// Wheel scrolls by matching records and resumes following at the end.
func (w *LogView) Wheel(e *input.Event) int {
	if e.Shift() {
		return 0
	}

	end := w.position()
	next := scalar.Clamp(w.first-e.Delta, 0, end)

	if next == w.first {
		return 0
	}

	w.first = next
	w.follow = w.first == end
	w.Invalidate()

	return 1
}

// DrawTree paints only records intersecting the viewport.
func (w *LogView) DrawTree(rd *rasm.Renderer) {
	rd.ClipPush(w.X, w.Y, w.W, w.H)

	defer rd.ClipPop()

	y, h := w.Y, scalar.IRound(rd.RowHeight())
	for i := w.first; i < w.Len() && y < w.Y+w.H; i++ {
		w.lines[w.matches[i]].draw(rd, &w.caption, rasm.Pixels(w.X+rd.Pad(), y, w.W-rd.Pad(), h))

		y += h
	}
}

func (w *LogView) index(i int) {
	if w.Filter == "" || strings.Contains(strings.ToLower(w.lines[i].text), w.Filter) {
		w.matches = append(w.matches, i)
	}
}

func (w *LogView) position() int {
	end := max(0, w.Len()-max(1, w.visible))
	if w.follow || w.first >= end {
		w.first = end
		w.follow = true
	}

	return end
}

func parseLine(s string) line {
	if !strings.Contains(s, "\x1b[") {
		return line{text: s}
	}

	var (
		plain strings.Builder
		spans []span
	)

	style := span{}

	for {
		before, rest, found := strings.Cut(s, "\x1b[")
		plain.WriteString(before)

		if !found {
			break
		}

		end := strings.IndexFunc(rest, func(r rune) bool { return r >= 0x40 && r <= 0x7e })
		if end < 0 {
			plain.WriteString(rest)

			break
		}

		if rest[end] == 'm' {
			style.apply(rest[:end])

			style.start = plain.Len()
			spans = append(spans, style)
		}

		s = rest[end+1:]
	}

	return line{text: plain.String(), spans: spans}
}

func (s *span) apply(params string) {
	palette := [16]uint32{
		0x000000, 0xcc3333, 0x33aa55, 0xccaa33, 0x3366cc, 0xaa44aa, 0x33aaaa, 0xcccccc,
		0x777777, 0xff6666, 0x66ff88, 0xffff66, 0x6699ff, 0xff77ff, 0x66ffff, 0xffffff,
	}

	fields := strings.Split(params, ";")
	for i := range fields {
		code, err := strconv.Atoi(fields[i])
		if err != nil && fields[i] != "" {
			continue
		}

		switch {
		case code == 0:
			*s = span{}
		case code == 1 || code == 22:
			s.bold = code == 1
		case code == 39:
			s.color = color.NRGBA{}
		case code == 38 || code == 48:
			return
		case code >= 30 && code <= 37, code >= 90 && code <= 97:
			index := code - 30
			if code >= 90 {
				index = code - 90 + 8
			}

			rgb := palette[index]

			s.color = colors.ARGB(rgb | 0xff000000)
		}
	}
}

func (l line) draw(rd *rasm.Renderer, caption *text.Text, r image.Rectangle) {
	bold, value, align := caption.Bold, caption.String, caption.Align
	defer func() { caption.Bold, caption.String, caption.Align = bold, value, align }()

	style := span{}

	for i := 0; i <= len(l.spans) && r.Dx() > 0; i++ {
		end := len(l.text)
		if i < len(l.spans) {
			end = l.spans[i].start
		}

		ink := style.color
		if ink.A == 0 {
			ink = rd.Foreground
		}

		span := l.text[style.start:end]

		caption.Bold = style.bold
		caption.Paint(rd, r, span, ink, rasm.AlignLeft, 0)

		if i < len(l.spans) {
			r.Min.X += scalar.IRound(caption.Width(rd, span))

			style = l.spans[i]
		}
	}
}
