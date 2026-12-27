// SPDX-License-Identifier: GPL-3.0-or-later

// Package diffview presents unified patches with foldable hunks.
package diffview

import (
	"image"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Hunk identifies a foldable section by its original @@ heading.
type Hunk struct {
	Header    string
	Collapsed bool
}

type row struct {
	left, right string
	header      int
	split       bool
}

// DiffView displays one patch with a shared vertical scroll position.
type DiffView struct {
	Patch   string
	caption text.Text
	rasm.Base
	Mode  Mode
	first int
	Rows  int
	lines []string
	hunks []Hunk
	rows  []row
}

// Init binds the diffview at its final address.
func (w *DiffView) Init() {
	if w.Widget != nil {
		return
	}

	rasm.InitBase(w)
	w.caption.InitCaption(&w.Base)
	if w.Rows <= 0 {
		w.Rows = 10
	}
	w.SetPatch(w.Patch)
}

// WidgetInfo exposes the patch as a read-only document.
func (*DiffView) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "diffview", A11yRole: a11y.RoleDocument, Flags: rasm.ClsInteractive}
}

// SetPatch replaces the patch, resets scrolling and opens every hunk.
func (w *DiffView) SetPatch(patch string) {
	w.Patch = patch
	w.Stale()

	w.lines = nil
	w.hunks = nil
	w.first = 0

	for line := range strings.SplitAfterSeq(patch, "\n") {
		if line == "" {
			continue
		}

		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		w.lines = append(w.lines, line)

		if strings.HasPrefix(line, "@@ ") {
			w.hunks = append(w.hunks, Hunk{Header: line})
		}
	}

	w.rebuild()
}

// HunkCount returns the number of @@ headers in the patch.
func (w *DiffView) HunkCount() int {
	return len(w.hunks)
}

// Hunk returns a snapshot by zero-based index, or false outside the patch.
func (w *DiffView) Hunk(index int) (Hunk, bool) {
	if index < 0 || index >= len(w.hunks) {
		return Hunk{}, false
	}

	return w.hunks[index], true
}

// SetCollapsed folds or opens one hunk, ignoring invalid indices.
func (w *DiffView) SetCollapsed(index int, closed bool) {
	w.Stale()

	if h, ok := w.Hunk(index); ok && h.Collapsed != closed {
		w.hunks[index].Collapsed = closed
		w.rebuild()
	}
}

// SetMode switches layouts while retaining folded hunks.
func (w *DiffView) SetMode(mode Mode) {
	w.Stale()

	if w.Mode != mode {
		w.Mode = mode
		w.rebuild()
	}
}

// Measure requests the preferred row count and room for two columns.
func (w *DiffView) Measure(rd *rasm.Renderer) (width, height float32) {
	return 24 * rd.LayoutUnit(), float32(w.Rows) * rd.LayoutUnit()
}

// Wheel scrolls the patch by display rows.
func (w *DiffView) Wheel(e *input.Event) int {
	if e.Shift() {
		return 0
	}

	next := scalar.Clamp(w.first-e.Delta, 0, w.maxScroll(rasm.RendererOf(w)))
	if next == w.first {
		return 0
	}

	w.first = next
	w.Invalidate()

	return 1
}

// Press toggles the hunk under a header click.
func (w *DiffView) Press(e *input.Event) int {
	i := w.first + (e.Y-w.Y)/rasm.RendererOf(w).Unit()
	if i < 0 || i >= len(w.rows) || w.rows[i].header == 0 {
		return 0
	}

	index := w.rows[i].header - 1
	w.SetCollapsed(index, !w.hunks[index].Collapsed)

	return 1
}

// Arrange fits the caption to the viewport.
func (w *DiffView) Arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)
}

// DrawTree clips each side independently and paints only visible rows.
func (w *DiffView) DrawTree(rd *rasm.Renderer) {
	w.first = min(w.first, w.maxScroll(rd))
	rd.ClipPush(w.X, w.Y, w.W, w.H)

	defer rd.ClipPop()

	y := w.Y
	for i := w.first; i < len(w.rows) && y < w.Y+w.H; i++ {
		r := w.rows[i]
		if r.split {
			w.drawCell(rd, rasm.Pixels(w.X, y, w.W/2, rd.Unit()), r.left, false)
			w.drawCell(rd, rasm.Pixels(w.X+w.W/2, y, w.W-w.W/2, rd.Unit()), r.right, false)
		} else {
			w.drawCell(rd, rasm.Pixels(w.X, y, w.W, rd.Unit()), r.left, r.header != 0)
		}

		y += rd.Unit()
	}
}

func (w *DiffView) maxScroll(rd *rasm.Renderer) int {
	return max(0, len(w.rows)-max(1, w.H/rd.Unit()))
}

func (w *DiffView) rebuild() {
	clear(w.rows)

	w.rows = w.rows[:0]

	h := 0
	inside, closed := false, false
	pair := -1

	for i, line := range w.lines {
		switch {
		case strings.HasPrefix(line, "@@ "):
			inside, closed = true, w.hunks[h].Collapsed
			h++

			prefix := "v "

			if closed {
				prefix = "> "
			}

			w.rows = append(w.rows, row{left: prefix + line, header: h})
			pair = -1
		case strings.HasPrefix(line, "diff "):
			inside, closed = false, false

			w.rows = append(w.rows, row{left: line})
		case closed:
			continue
		case inside && w.Mode == SideBySide:
			pair = w.addSplit(i, pair)
		default:
			w.rows = append(w.rows, row{left: line})
		}
	}

	w.first = min(w.first, w.maxScroll(rasm.RendererOf(w)))
	w.Invalidate()
}

func (w *DiffView) addSplit(i, pair int) int {
	line := w.lines[i]
	owner := line

	if line == `\ No newline at end of file` && i > 0 {
		owner = w.lines[i-1]
	}

	r := row{left: line, right: line, split: true}

	switch {
	case strings.HasPrefix(owner, "-"):
		if pair < 0 || w.rows[len(w.rows)-1].right != "" {
			pair = len(w.rows)
		}

		r.right = ""
	case strings.HasPrefix(owner, "+"):
		if pair >= 0 && pair < len(w.rows) {
			w.rows[pair].right = line

			return pair + 1
		}

		r.left = ""
		pair = -1
	default:
		pair = -1
	}

	w.rows = append(w.rows, r)

	return pair
}

func (w *DiffView) drawCell(rd *rasm.Renderer, r image.Rectangle, line string, header bool) {
	if line == "" || r.Dx() <= 0 {
		return
	}

	var tint [4]float32

	switch {
	case header:
		tint = [4]float32{0.32, 0.52, 0.9, 0.24}
	case line[0] == '-':
		tint = [4]float32{0.95, 0.24, 0.22, 0.22}
	case line[0] == '+':
		tint = [4]float32{0.2, 0.8, 0.35, 0.22}
	}

	if tint[3] != 0 {
		rd.RoundBox(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 0, rasm.CnrAll, tint)
	}

	rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())

	w.caption.Bold = header
	w.caption.Paint(rd, r, line, rd.Theme.Text, rasm.AlignLeft, rd.Pad())
	rd.ClipPop()
}

// Mode selects how changed lines share rows.
type Mode int

// Unified stacks edits; SideBySide pairs deletions with subsequent additions.
const (
	Unified Mode = iota
	SideBySide
)
