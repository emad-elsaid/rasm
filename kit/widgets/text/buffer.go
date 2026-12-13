// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"unicode/utf8"

	"github.com/emad-elsaid/bui-go/kit"
)

// taChanged is ta_changed.
func taChanged(rd *kit.Renderer, n *kit.Node) {
	taReindex(rd, n)
	kit.Invalidate(n)
	t := taSync(rd, n)
	kit.Emit(n, kit.EvChange, nil, float64(t.caret), 0)
}

// taInsertRaw is ta_insert_raw: spans stay attached to their text.
func taInsertRaw(t *textareaData, off int, s string) {
	n := len(s)
	off = kit.ClampI(off, 0, t.len)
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

// taDeleteRaw is ta_delete_raw.
func taDeleteRaw(t *textareaData, a, b int) {
	a = kit.ClampI(a, 0, t.len)
	b = kit.ClampI(b, a, t.len)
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

// TextareaInsert is BK_textarea_insert.
func TextareaInsert(n *kit.Node, off int, text string) {
	rd := kit.RendererOf(n)
	t := taSync(rd, n)
	off = kit.ClampI(off, 0, t.len)
	taInsertRaw(t, off, text)
	if t.caret >= off {
		t.caret += len(text)
	}
	t.anchor = -1
	taReindex(rd, n)
	kit.Invalidate(n)
}

// TextareaDelete is BK_textarea_delete.
func TextareaDelete(n *kit.Node, a, b int) {
	rd := kit.RendererOf(n)
	t := taSync(rd, n)
	a = kit.ClampI(a, 0, t.len)
	b = kit.ClampI(b, a, t.len) // a reversed range deletes nothing
	taDeleteRaw(t, a, b)
	if t.caret > a {
		t.caret = max(a, t.caret-(b-a))
	}
	t.anchor = -1
	taReindex(rd, n)
	kit.Invalidate(n)
}

// TextareaDeleteSurrounding is the text-input delete_surrounding_text hook:
// up to before/after bytes around the caret, clamped to whole runes. The
// deletes go through the key path so undo and live changes still apply.
func TextareaDeleteSurrounding(n *kit.Node, before, after int) bool {
	t := taSync(kit.RendererOf(n), n)
	ctx := n.Ctx()
	if t == nil || ctx == nil {
		return false
	}
	a, b := taRuneWindow(t.text, t.caret, before, after)
	nb := utf8.RuneCountInString(t.text[a:t.caret])
	na := utf8.RuneCountInString(t.text[t.caret:b])
	t.anchor = -1 // surrounding deletion ignores the selection
	for i := 0; i < nb; i++ {
		ctx.Key("", "BackSpace", 0)
	}
	for i := 0; i < na; i++ {
		ctx.Key("", "Delete", 0)
	}
	return nb+na > 0
}

// taRuneWindow clamps a caret's before/after byte window to rune starts.
func taRuneWindow(s string, caret, before, after int) (a, b int) {
	caret = kit.ClampI(caret, 0, len(s))
	a, b = max(0, caret-before), min(len(s), caret+after)
	for a < caret && a > 0 && !utf8.RuneStart(s[a]) {
		a++
	}
	for b > caret && b < len(s) && !utf8.RuneStart(s[b]) {
		b--
	}
	return a, b
}

// TextareaCaret is BK_textarea_caret.
func TextareaCaret(n *kit.Node) int { return taSync(kit.RendererOf(n), n).caret }

// TextareaSetCaret is BK_textarea_set_caret.
func TextareaSetCaret(n *kit.Node, off int) {
	t := taSync(kit.RendererOf(n), n)
	t.caret = kit.ClampI(off, 0, t.len)
	t.anchor = -1
	kit.Invalidate(n)
}

// TextareaSelection is BK_textarea_selection.
func TextareaSelection(n *kit.Node) (start, end int, ok bool) {
	t := taSync(kit.RendererOf(n), n)
	if t.anchor < 0 || t.anchor == t.caret {
		return 0, 0, false
	}
	start, end = t.anchor, t.caret
	if start > end {
		start, end = end, start
	}
	return start, end, true
}

// TextareaSetSelection is BK_textarea_set_selection.
func TextareaSetSelection(n *kit.Node, a, b int) {
	t := taSync(kit.RendererOf(n), n)
	t.anchor = kit.ClampI(a, 0, t.len)
	t.caret = kit.ClampI(b, 0, t.len)
	kit.Invalidate(n)
}

// TextareaSetSpans is BK_textarea_set_spans.
func TextareaSetSpans(n *kit.Node, spans []TextSpan) {
	t := taSync(kit.RendererOf(n), n)
	t.spans = append([]TextSpan(nil), spans...)
	kit.Invalidate(n)
}

// TextareaSee is BK_textarea_see: scroll so the offset shows.
func TextareaSee(n *kit.Node, off int) {
	t := taSync(kit.RendererOf(n), n)
	line := taLineOf(t, kit.ClampI(off, 0, t.len))
	vis := visibleLines(n)
	if line < t.scroll {
		t.scroll = line
	} else if line >= t.scroll+vis {
		t.scroll = line - vis + 1
	}
	kit.Invalidate(n)
}

// TextareaSetText is bk_textarea_set_text ("value").
func TextareaSetText(n *kit.Node, s string) bool {
	rd := kit.RendererOf(n)
	t := taSync(rd, n)
	taDeleteRaw(t, 0, t.len)
	t.spans = nil
	taInsertRaw(t, 0, s)
	t.caret = min(t.caret, t.len)
	t.anchor = -1
	taReindex(rd, n)
	kit.Invalidate(n)
	return true
}

// TextareaText is bk_textarea_text.
func TextareaText(n *kit.Node) string { return taSync(kit.RendererOf(n), n).text }

// taMove is move.
func taMove(t *textareaData, to int, extend bool) {
	if extend {
		if t.anchor < 0 {
			t.anchor = t.caret
		}
	} else {
		t.anchor = -1
	}
	t.caret = kit.ClampI(to, 0, t.len)
}

// taDeleteSelection is delete_selection.
func taDeleteSelection(rd *kit.Renderer, n *kit.Node) bool {
	a, b, ok := TextareaSelection(n)
	if !ok {
		return false
	}
	kit.RecordUndo(n, kit.UndoText)
	t := taSync(rd, n)
	taDeleteRaw(t, a, b)
	t.caret = a
	t.anchor = -1
	return true
}

// TextareaDeleteSelection is bk_textarea_delete_selection.
func TextareaDeleteSelection(n *kit.Node) bool {
	rd := kit.RendererOf(n)
	if taDeleteSelection(rd, n) {
		taReindex(rd, n)
		return true
	}
	return false
}
