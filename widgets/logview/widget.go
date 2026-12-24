// SPDX-License-Identifier: GPL-3.0-or-later

// Package logview displays filterable, append-only logs with ANSI colors.
package logview

import (
	"image"
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	captions "github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/list"
)

// LogView follows new matches until the user scrolls away from the bottom.
type LogView struct {
	caption *captions.Label
	rasm.Base
	lines   []line
	matches []int
	filter  string
	view    list.Viewport
	follow  bool
	limit   int
}

// New creates an empty log following its last visible line.
func New(o Opt) *LogView {
	w := &LogView{filter: strings.ToLower(o.Filter), follow: true, limit: o.Limit}

	w.view.Init(o.Rows)
	rasm.InitBase(w)

	w.caption = captions.New("", captions.Opt{CaptionOf: &w.Base})
	o.Apply(w)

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
			w.view.First = max(0, w.view.First-1)
		}

		for j := range w.matches {
			w.matches[j] -= drop
		}
	}

	w.Invalidate()
}

// Clear releases every record and resumes following with the same filter.
func (w *LogView) Clear() {
	w.Stale()

	w.lines = nil
	w.matches = nil
	w.view.First = 0
	w.follow = true
	w.Invalidate()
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

// Measure requests the configured row count.
func (w *LogView) Measure(rd *rasm.Renderer) (float32, float32) {
	return 20 * rd.LayoutUnit(), float32(w.view.Rows) * rd.LayoutUnit()
}

// Wheel scrolls by matching records and resumes following at the end.
func (w *LogView) Wheel(e *input.Event) int {
	if e.Shift() {
		return 0
	}

	end := w.position(rasm.RendererOf(w))
	moved := w.view.ScrollRows(&w.Base, end, e.Delta)

	w.follow = w.view.First == end

	return moved
}

// Arrange fits the caption to the viewport.
func (w *LogView) Arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)
}

// DrawTree paints only records intersecting the viewport.
func (w *LogView) DrawTree(rd *rasm.Renderer) {
	w.position(rd)
	w.view.DrawRows(&w.Base, rd, w.Len(), func(i, y int) {
		w.lines[w.matches[i]].draw(rd, w.caption, rasm.Pixels(w.X+rd.Pad(), y, w.W-rd.Pad(), rd.Unit()))
	})
}

func (w *LogView) index(i int) {
	if w.filter == "" || strings.Contains(strings.ToLower(w.lines[i].text), w.filter) {
		w.matches = append(w.matches, i)
	}
}

func (w *LogView) position(rd *rasm.Renderer) int {
	end := w.view.LastStart(&w.Base, rd, w.Len())
	if w.follow || w.view.First >= end {
		w.view.First = end
		w.follow = true
	}

	return end
}

type line struct {
	text  string
	spans []span
}

type span struct {
	start int
	color [4]uint8
	bold  bool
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
			s.color = [4]uint8{}
		case code == 38 || code == 48:
			return
		case code >= 30 && code <= 37, code >= 90 && code <= 97:
			index := code - 30
			if code >= 90 {
				index = code - 90 + 8
			}

			rgb := palette[index]

			s.color = [4]uint8{uint8(rgb >> 16 & 0xff), uint8(rgb >> 8 & 0xff), uint8(rgb & 0xff), 255}
		}
	}
}

func (l line) draw(rd *rasm.Renderer, caption *captions.Label, r image.Rectangle) {
	style := span{}

	for i := 0; i <= len(l.spans) && r.Dx() > 0; i++ {
		end := len(l.text)
		if i < len(l.spans) {
			end = l.spans[i].start
		}

		color := style.color
		if color[3] == 0 {
			color = rd.Theme.Text
		}

		text := l.text[style.start:end]

		caption.Bold = style.bold
		caption.Paint(rd, r, text, color, rasm.AlignLeft, 0)

		if i < len(l.spans) {
			r.Min.X += scalar.IRound(caption.Width(rd, text))

			style = l.spans[i]
		}
	}
}
