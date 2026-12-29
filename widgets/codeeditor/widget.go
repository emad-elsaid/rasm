// SPDX-License-Identifier: GPL-3.0-or-later

// Package codeeditor edits source with token styling, diagnostics, completions and folding.
package codeeditor

import (
	"go/scanner"
	"go/token"
	"image/color"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
)

// CodeEditor shares textarea editing, selection, undo and IME behavior.
type CodeEditor struct {
	textarea.Textarea

	hint        text.Text
	Highlight   func(string) []textarea.TextSpan
	Diagnose    func(string) []Diagnostic
	Complete    func(string, int) []string
	diagnostics []Diagnostic
	choices     []string
	choice      int
	source      string
	start, end  int
	markerEnd   int
}

// Diagnostic marks a half-open byte range and explains the problem.
type Diagnostic struct {
	Start, End int
	Message    string
}

// Init binds the codeeditor at its final address.
func (w *CodeEditor) Init() {
	if w.Widget() != nil {
		return
	}

	w.InitFor(w)
	w.hint.Meta.SetDecorative()

	w.BeforeChange = w.refresh
	w.refresh()
}

// ChildCount reports the number of inline controls.
func (*CodeEditor) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *CodeEditor) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.hint
	}

	return nil
}

// Metadata exposes the multiline editing capabilities under the codeeditor name.
func (w *CodeEditor) Metadata() rasm.Metadata {
	info := w.Textarea.Metadata()

	info.Name = "codeeditor"

	info.Flags |= rasm.ClsBoundedTree

	return info
}

// TextValue returns the complete source, including folded text.
func (w *CodeEditor) TextValue() string {
	if w.end > 0 {
		return w.source
	}

	return w.Textarea.TextValue()
}

// IndexAt maps window coordinates to a byte offset in the full source.
func (w *CodeEditor) IndexAt(x, y int) int {
	return w.sourceOffset(w.Textarea.IndexAt(x, y))
}

// SetTextValue replaces the document silently and removes any fold.
func (w *CodeEditor) SetTextValue(s string) {
	w.replace(s)
	w.refresh()
}

// SetValueString replaces the document and notifies listeners on change.
func (w *CodeEditor) SetValueString(s string) {
	if w.TextValue() == s {
		return
	}

	rasm.RecordUndo(w, rasm.UndoText)
	w.Unfold()
	w.replace(s)
	rasm.Changed(w)
}

// Diagnostics returns a snapshot for the current full document.
func (w *CodeEditor) Diagnostics() []Diagnostic {
	return slices.Clone(w.diagnostics)
}

// Fold collapses the lines after first through last (zero-based, inclusive).
func (w *CodeEditor) Fold(first, last int) bool {
	s := w.TextValue()
	lines := strings.Split(s, "\n")

	if first < 0 || last <= first || last >= len(lines) {
		return false
	}

	w.Unfold()

	w.source = s
	for _, line := range lines[:first+1] {
		w.start += len(line) + 1
	}

	w.start--

	w.end = w.start
	for _, line := range lines[first+1 : last+1] {
		w.end += len(line) + 1
	}

	if strings.HasSuffix(lines[first], "\r") {
		w.start--
	}

	if last+1 < len(lines) && strings.HasSuffix(lines[last], "\r") {
		w.end--
	}

	w.choices = nil

	setMarker := func(marker string) {
		w.markerEnd = w.start + len(marker)
		w.Textarea.SetTextValue(s[:w.start] + marker + s[w.end:])
		textarea.SetCaret(&w.Textarea, w.start)
	}

	setMarker("…")

	if textarea.Caret(&w.Textarea) != w.start {
		// A word joiner breaks the grapheme without adding visible space.
		setMarker("\u2060…")
	}

	w.style()

	return true
}

// Unfold restores the hidden lines and maps the current selection back to source bytes.
func (w *CodeEditor) Unfold() {
	if w.end == 0 {
		return
	}

	a, b, selected := textarea.Selection(&w.Textarea)
	caret := w.sourceOffset(textarea.Caret(&w.Textarea))

	a, b = w.sourceOffset(a), w.sourceOffset(b)

	w.SetTextValue(w.source)

	if selected {
		if caret == a {
			a, b = b, a
		}

		textarea.SetSelection(&w.Textarea, a, b)
	} else {
		textarea.SetCaret(&w.Textarea, caret)
	}
}

// DeleteSelection expands a fold before deleting the selected source.
func (w *CodeEditor) DeleteSelection() bool {
	w.Unfold()

	ok := w.Textarea.DeleteSelection()
	if ok {
		w.refresh()
	}

	return ok
}

// DeleteSurrounding expands a fold before deleting whole runes around the caret.
func (w *CodeEditor) DeleteSurrounding(before, after int) bool {
	w.Unfold()

	return w.Textarea.DeleteSurrounding(before, after)
}

// Key opens completion with Ctrl+Space and expands folded text before editing.
func (w *CodeEditor) Key(e *input.Event) int {
	if w.Ctx() == nil || w.Ctx().Focus != &w.Base || !w.Enabled() {
		return 0
	}

	if e.Ctrl() && e.Shift() && input.KeysymIs(e.Keysym, "f") {
		return scalar.Btoi(w.toggleFold())
	}

	w.Unfold()

	if e.Ctrl() && input.KeysymIs(e.Keysym, "space") && w.Complete != nil {
		w.choices = slices.Clone(w.Complete(w.TextValue(), textarea.Caret(&w.Textarea)))
		w.choice = 0
		w.Invalidate()

		return 1
	}

	if len(w.choices) > 0 && w.completionKey(e.Keysym) {
		return 1
	}

	return w.Textarea.Key(e)
}

// Press dismisses any completion before placing the caret.
func (w *CodeEditor) Press(e *input.Event) int {
	w.choices = nil

	return w.Textarea.Press(e)
}

// Layout fits the diagnostic to the editor viewport.
func (w *CodeEditor) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	return w.Textarea.Layout(rd, limits)
}

// Placed fits the hint after updating the text wrap width.
func (w *CodeEditor) Placed(rd *rasm.Renderer) {
	w.Textarea.Placed(rd)

	if w.hint.Parent() != &w.Base {
		return
	}

	rasm.Arrange(&w.hint, float32(w.X), float32(w.Y+w.H-rd.Unit()), float32(w.W), float32(rd.Unit()), rd)
}

// DrawTree overlays the selected completion or the diagnostic under the caret.
func (w *CodeEditor) DrawTree(rd *rasm.Renderer) {
	w.Draw(rd)

	if w.Ctx() == nil || w.Ctx().Focus != &w.Base || w.end > 0 {
		return
	}

	msg := w.message()
	if msg == "" {
		return
	}

	h := rd.Unit()
	line := rasm.Pixels(w.X, w.Y+w.H-h, w.W, h)
	rd.ClipPush(w.X, w.Y, w.W, w.H)
	rd.Fill(float32(w.X), float32(line.Min.Y), float32(w.W), float32(h), color.NRGBA{32, 36, 48, 255})

	rd.ClipPop()
	w.hint.Paint(rd, rasm.NodeRect(&w.hint), msg, color.NRGBA{255, 255, 255, 255}, w.hint.Align, 4)
}

func (w *CodeEditor) sourceOffset(i int) int {
	if w.end == 0 || i <= w.start {
		return i
	}

	if i < w.markerEnd {
		return w.start
	}

	return w.end + i - w.markerEnd
}

func (w *CodeEditor) replace(s string) {
	w.source, w.start, w.end, w.markerEnd = "", 0, 0, 0
	w.Textarea.SetTextValue(s)
}

func (w *CodeEditor) toggleFold() bool {
	if w.end > 0 {
		w.Unfold()

		return true
	}

	a, b, selected := textarea.Selection(&w.Textarea)
	if !selected {
		return false
	}

	s := w.TextValue()
	first := strings.Count(s[:a], "\n")

	return w.Fold(first, first+strings.Count(s[a:b-1], "\n"))
}

func (w *CodeEditor) message() string {
	if len(w.choices) > 0 {
		return w.choices[w.choice]
	}

	caret := textarea.Caret(&w.Textarea)
	for _, d := range w.diagnostics {
		if caret >= d.Start && caret < d.End {
			return d.Message
		}
	}

	return ""
}

func (w *CodeEditor) completionKey(key string) bool {
	w.Invalidate()

	n := len(w.choices)

	switch key {
	case "Up":
		w.choice = (w.choice + n - 1) % n
	case "Down":
		w.choice = (w.choice + 1) % n
	case "Escape":
		w.choices = nil
	case "Tab", "Return", "KP_Enter":
		choice := w.choices[w.choice]

		w.choices = nil
		w.accept(choice)
	default:
		w.choices = nil

		return false
	}

	return true
}

func (w *CodeEditor) accept(choice string) {
	if !w.HasSelection() {
		s := w.TextValue()
		end := textarea.Caret(&w.Textarea)

		start := end
		for start > 0 {
			r, size := utf8.DecodeLastRuneInString(s[:start])
			if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				break
			}

			start -= size
		}

		textarea.SetSelection(&w.Textarea, start, end)
	}

	w.Textarea.Key(&input.Event{Keysym: "Paste", Text: choice})
}

func (w *CodeEditor) refresh() {
	w.choices = nil
	if w.Diagnose != nil {
		w.diagnostics = slices.Clone(w.Diagnose(w.TextValue()))
	}

	w.style()
}

func (w *CodeEditor) style() {
	s := w.TextValue()
	highlight := w.Highlight

	if highlight == nil {
		highlight = goSpans
	}

	spans := slices.Clone(highlight(s))
	for _, d := range w.diagnostics {
		spans = append(spans, textarea.TextSpan{
			Start: d.Start, End: d.End,
			HasBackgroundColor: true, BackgroundColor: color.NRGBA{255, 26, 26, 102},
		})
	}

	valid := spans[:0]

	for i, span := range spans {
		if span.Start >= span.End || !boundary(s, span.Start) || !boundary(s, span.End) {
			continue
		}

		if w.end > 0 && span.End > w.start {
			if span.Start < w.start {
				prefix := span

				prefix.End = w.start
				valid = append(valid, prefix)
			}

			if span.End <= w.end {
				continue
			}

			// Force append to detach if the suffix would overwrite the next input.
			if i+1 < len(spans) && len(valid) == i+1 && &valid[i] == &spans[i] {
				valid = slices.Clip(valid)
			}

			delta := w.end - w.markerEnd

			span.Start, span.End = max(span.Start, w.end)-delta, span.End-delta
		}

		valid = append(valid, span)
	}

	textarea.SetSpans(&w.Textarea, valid)
}

func boundary(s string, i int) bool {
	return i == len(s) || i >= 0 && i < len(s) && utf8.RuneStart(s[i])
}

func goSpans(s string) []textarea.TextSpan {
	file := token.NewFileSet().AddFile("", -1, len(s))

	var scan scanner.Scanner

	scan.Init(file, []byte(s), func(token.Position, string) {}, scanner.ScanComments)

	var spans []textarea.TextSpan

	for {
		pos, tok, lit := scan.Scan()
		start := file.Offset(pos)
		span := textarea.TextSpan{Start: start, End: start + len(lit), HasColor: true}

		switch {
		case tok == token.EOF:
			return spans
		case tok.IsKeyword():
			span.Color = color.NRGBA{140, 153, 255, 255}
		case tok == token.COMMENT:
			span.Color = color.NRGBA{102, 179, 115, 255}
		case tok.IsLiteral() && tok != token.IDENT:
			span.Color = color.NRGBA{255, 166, 89, 255}
		default:
			continue
		}

		spans = append(spans, span)
	}
}
