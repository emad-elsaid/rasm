// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
)

func taChanged(rd *rasm.Renderer, n *Textarea) {
	taReindex(rd, n)
	n.Invalidate()
	if n.OnChange != nil {
		n.OnChange()
	}
	t := taSync(rd, n)
	rasm.Emit(n, rasm.EvChange, nil, float64(t.caret), 0)
}

// taInsertRaw keeps spans attached to their text.
func taInsertRaw(t *textareaData, off int, s string) {
	n := len(s)
	off = rasm.ClampI(off, 0, t.len)
	t.text = t.text[:off] + s + t.text[off:]

	t.len += n
	for i := range t.spans {
		if t.spans[i].Start >= off {
			t.spans[i].Start += n
		}
		if t.spans[i].End > off {
			t.spans[i].End += n
		}
	}
}

func taDeleteRaw(t *textareaData, a, b int) {
	a = rasm.ClampI(a, 0, t.len)
	b = rasm.ClampI(b, a, t.len)
	t.text = t.text[:a] + t.text[b:]

	t.len -= b - a
	for i := range t.spans {
		s := &t.spans[i]
		if s.Start >= b {
			s.Start -= b - a
		} else {
			s.Start = min(s.Start, a)
		}
		if s.End >= b {
			s.End -= b - a
		} else {
			s.End = min(s.End, a)
		}
	}
}

// TextareaInsert inserts text at a byte offset.
func TextareaInsert(n *Textarea, off int, text string) {
	rd := rasm.RendererOf(n)
	t := taSync(rd, n)
	off = rasm.ClampI(off, 0, t.len)
	taInsertRaw(t, off, text)
	if t.caret >= off {
		t.caret += len(text)
	}
	t.anchor = -1

	taReindex(rd, n)
	n.Invalidate()
}

// TextareaDelete removes the text between two byte offsets.
func TextareaDelete(n *Textarea, a, b int) {
	rd := rasm.RendererOf(n)
	t := taSync(rd, n)
	a = rasm.ClampI(a, 0, t.len)
	b = rasm.ClampI(b, a, t.len) // a reversed range deletes nothing
	taDeleteRaw(t, a, b)
	if t.caret > a {
		t.caret = max(a, t.caret-(b-a))
	}
	t.anchor = -1

	taReindex(rd, n)
	n.Invalidate()
}

// TextareaDeleteSurrounding deletes up to before and after bytes at rune boundaries, preserving undo and live updates.
func TextareaDeleteSurrounding(n *Textarea, before, after int) bool {
	return n.DeleteSurrounding(before, after)
}

// DeleteSurrounding deletes whole runes around the caret through the key path.
func (w *Textarea) DeleteSurrounding(before, after int) bool {
	t := taSync(rasm.RendererOf(w), w)
	ctx := w.Ctx()
	if ctx == nil {
		return false
	}
	a, b := taRuneWindow(t.text, t.caret, before, after)
	nb := utf8.RuneCountInString(t.text[a:t.caret])
	na := utf8.RuneCountInString(t.text[t.caret:b])
	t.anchor = -1 // surrounding deletion ignores the selection

	for range nb {
		ctx.Key("", "BackSpace", 0)
	}

	for range na {
		ctx.Key("", "Delete", 0)
	}

	return nb+na > 0
}

// taRuneWindow clamps a caret's before/after byte window to rune starts.
func taRuneWindow(s string, caret, before, after int) (a, b int) {
	caret = rasm.ClampI(caret, 0, len(s))

	a, b = max(0, caret-before), min(len(s), caret+after)
	for a < caret && a > 0 && !utf8.RuneStart(s[a]) {
		a++
	}

	for b > caret && b < len(s) && !utf8.RuneStart(s[b]) {
		b--
	}

	return a, b
}

// TextareaCaret returns the caret's byte offset.
func TextareaCaret(n *Textarea) int {
	return taSync(rasm.RendererOf(n), n).caret
}

// TextareaSetCaret moves the caret to a byte offset.
func TextareaSetCaret(n *Textarea, off int) {
	t := taSync(rasm.RendererOf(n), n)
	t.caret = rasm.ClampI(off, 0, t.len)
	t.anchor = -1
	n.Invalidate()
}

// TextareaDeleteSelection removes the selection and reports whether text was deleted.
func TextareaDeleteSelection(n *Textarea) bool {
	return n.DeleteSelection()
}

// DeleteSelection reports whether it removed selected text.
func (w *Textarea) DeleteSelection() bool {
	rd := rasm.RendererOf(w)
	if taDeleteSelection(rd, w) {
		taReindex(rd, w)

		return true
	}

	return false
}

// TextareaSelection returns the selected byte range and whether a selection exists.
func TextareaSelection(n *Textarea) (start, end int, ok bool) {
	return n.selection()
}

// HasSelection reports whether the editor has a nonempty selection.
func (w *Textarea) HasSelection() bool {
	_, _, ok := w.selection()

	return ok
}

func (w *Textarea) selection() (start, end int, ok bool) {
	t := taSync(rasm.RendererOf(w), w)
	if t.anchor < 0 || t.anchor == t.caret {
		return 0, 0, false
	}
	start, end = t.anchor, t.caret
	if start > end {
		start, end = end, start
	}

	return start, end, true
}

// TextareaSetSelection selects text between two byte offsets.
func TextareaSetSelection(n *Textarea, a, b int) {
	t := taSync(rasm.RendererOf(n), n)
	t.anchor = rasm.ClampI(a, 0, t.len)
	t.caret = rasm.ClampI(b, 0, t.len)
	n.Invalidate()
}

// TextareaSetSpans replaces the styling for byte ranges in the text.
func TextareaSetSpans(n *Textarea, spans []TextSpan) {
	t := taSync(rasm.RendererOf(n), n)
	t.spans = append([]TextSpan(nil), spans...)
	n.Invalidate()
}

// TextareaSee scrolls the given byte offset into view.
func TextareaSee(n *Textarea, off int) {
	n.see(off)
}

func (w *Textarea) see(off int) {
	t := taSync(rasm.RendererOf(w), w)
	line := taLineOf(t, rasm.ClampI(off, 0, t.len))
	vis := visibleLines(w)
	if line < t.scroll {
		t.scroll = line
	} else if line >= t.scroll+vis {
		t.scroll = line - vis + 1
	}
	w.Invalidate()
}

// TextareaSetText replaces the entire buffer and clears its styling.
func TextareaSetText(n *Textarea, s string) bool {
	n.replaceText(s)

	return true
}

func (w *Textarea) replaceText(s string) {
	rd := rasm.RendererOf(w)
	t := taSync(rd, w)
	taDeleteRaw(t, 0, t.len)
	t.spans = nil
	taInsertRaw(t, 0, s)
	t.caret = min(t.caret, t.len)
	t.anchor = -1

	taReindex(rd, w)
	w.Invalidate()
}

// TextareaText returns the current buffer contents.
func TextareaText(n *Textarea) string {
	return n.TextValue()
}

func taMove(t *textareaData, to int, extend bool) {
	if extend {
		if t.anchor < 0 {
			t.anchor = t.caret
		}
	} else {
		t.anchor = -1
	}
	t.caret = rasm.ClampI(to, 0, t.len)
}

func taDeleteSelection(rd *rasm.Renderer, n *Textarea) bool {
	a, b, ok := n.selection()
	if !ok {
		return false
	}
	rasm.RecordUndo(n, rasm.UndoText)
	t := taSync(rd, n)
	taDeleteRaw(t, a, b)
	t.caret = a
	t.anchor = -1

	return true
}
