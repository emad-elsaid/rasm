// Multi-line text areas: a UTF-8 buffer with caret, selection, colored
// spans (tags), wrapping, vertical scrolling and editing keys.
// Faithful port of upstream kit/intern/kit_textarea.c's TAData, line
// breaking, input, drawing and the BK_textarea_* helpers.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package textarea

import (
	"strings"
	"unicode/utf8"

	"github.com/emad-elsaid/bui-go/core"
	"github.com/emad-elsaid/bui-go/kit"
)

// TextSpan is BKTextSpan: a styled byte range (Tk text tags).
type TextSpan struct {
	Start, End int
	Fg, Bg     [4]float32
	HasFg      bool
	HasBg      bool
}

// textareaData is TAData.
type textareaData struct {
	text      string
	len       int
	caret     int
	anchor    int // < 0: no selection
	wantX     float32
	scroll    int // first visible line
	lines     []int
	soft      []bool // soft[i]: line i continues line i-1 (wrapped)
	nlines    int
	grow      bool // wraps at the width, sized by its lines (field-sizing: content)
	nowrap    bool // "wrap" 0: the browser look's wrap="off"
	wrappedPx int
	wrappedH  int
	barDrag   bool
	pad       [4]float32 // CSS padding (top, right, bottom, left) of a growing field
	maxH      float32    // CSS max-height of a growing field (0: none)
	measureW  int        // a width to measure the natural height at (0: the node's own)
	spans     []TextSpan
	rowsSet   bool        // "rows" was given (the browser look defaults to 2)
	ime       kit.ImeComp // the IME composition at the caret
}

// taLineH is the C's line_h.
func taLineH() int { return kit.IRound(0.8 * float32(kit.Unit())) }

// taLineHeight is ta_line_h. The HTML look's 15px lines are deferred.
func taLineHeight(n *kit.Node) int { return taLineH() }

// taPadX is ta_pad_x. The HTML branch is deferred.
func taPadX(n *kit.Node) int { return kit.Pad() }

// taPadY is ta_pad_y. The HTML branch is deferred.
func taPadY(n *kit.Node) int { return kit.Pad() / 2 }

// taIns is ta_ins: the text's inset on a side (0 top, 1 right, 2 bottom, 3 left).
func taIns(n *kit.Node, side int) int {
	t := taData(n)
	base := taPadY(n)
	if side&1 != 0 {
		base = taPadX(n)
	}
	if t.grow {
		base += kit.IRound(hpx(t.pad[side]))
	}
	return base
}

// hpx is bk_hpx: CSS px to device px.
func hpx(css float32) float32 { return css * kit.Scale() }

// taData is TAR(n).
func taData(n *kit.Node) *textareaData {
	t, _ := n.Ext.(*textareaData)
	return t
}

// taSplit is ta_split: the text as visual lines. With store, the line
// starts and whether each continues the line before are kept.
func taSplit(rd *kit.Renderer, n *kit.Node, t *textareaData, wrapPx int, store bool) int {
	var lines []int
	var soft []bool
	count := 0
	a := 0
	for {
		b := a
		for b < t.len && t.text[b] != '\n' {
			b++
		}
		start := a
		for {
			end := b
			if wrapPx > 0 && b > start && rd.TextWidth(t.text[start:b], false) > float32(wrapPx) {
				i := start
				afterSpace := -1
				for i < b {
					nx := core.StrCursorStepUTF8(t.text, i, core.CursorDirNext, core.CursorJumpNone, true)
					if i > start && rd.TextWidth(t.text[start:min(nx, t.len)], false) > float32(wrapPx) {
						break
					}
					if i < t.len && t.text[i] == ' ' {
						afterSpace = nx
					}
					i = nx
				}
				if i < b && afterSpace > start {
					end = afterSpace
				} else {
					end = i
				}
			}
			if store {
				lines = append(lines, start)
				soft = append(soft, start != a)
			}
			count++
			if end >= b {
				break
			}
			start = end
		}
		if b >= t.len {
			break
		}
		a = b + 1
	}
	if store {
		t.lines = lines
		t.soft = soft
	}
	return count
}

// taWraps is ta_wraps.
func taWraps(n *kit.Node) bool {
	t := taData(n)
	return t.grow || (n.Flags&kit.NFHTML != 0 && !t.nowrap)
}

// taWrapPx is ta_wrap_px: the width the text may use (0: no wrapping).
func taWrapPx(n *kit.Node, w int) int {
	if taWraps(n) && w > 0 {
		return max(1, w-taIns(n, 1)-taIns(n, 3))
	}
	return 0
}

// taBarW is ta_bar_w.
func taBarW() int { return max(2, kit.IRound(hpx(5))) }

// taBarPad is ta_bar_pad.
func taBarPad() int { return max(1, kit.IRound(hpx(2))) }

// taReindex is ta_reindex.
func taReindex(rd *kit.Renderer, n *kit.Node) {
	t := taData(n)
	wrap := taWrapPx(n, n.W)
	t.wrappedPx = wrap
	t.wrappedH = n.H
	t.nlines = taSplit(rd, n, t, wrap, true)
	if wrap > 0 && n.H > 0 && t.nlines > visibleLines(n) {
		// the scroller takes its width from the text
		t.nlines = taSplit(rd, n, t, max(1, wrap-taBarW()-taBarPad()), true)
	}
}

// taSync is ta_sync: the data with the lines wrapped for the current width.
func taSync(rd *kit.Renderer, n *kit.Node) *textareaData {
	t := taData(n)
	wrap := taWrapPx(n, n.W)
	if wrap != t.wrappedPx || (wrap > 0 && t.wrappedH != n.H) {
		taReindex(rd, n)
	}
	return t
}

// taLineEnd is line_end.
func taLineEnd(t *textareaData, line int) int {
	if line+1 < t.nlines {
		if t.soft[line+1] {
			return t.lines[line+1]
		}
		return t.lines[line+1] - 1
	}
	return t.len
}

// taLineHardEnd is line_hard_end: the line ends at a newline, not a wrap.
func taLineHardEnd(t *textareaData, line int) bool {
	return line+1 < t.nlines && !t.soft[line+1]
}

// taLineOf is line_of.
func taLineOf(t *textareaData, off int) int {
	lo, hi := 0, t.nlines-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if t.lines[mid] <= off {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

// taInit is ta_init.
func taInit(n *kit.Node) {
	t := &textareaData{anchor: -1}
	n.Ext = t
	taReindex(kit.RendererOf(n), n)
	n.Rows = 8
}

// taFree is ta_free.
func taFree(n *kit.Node) { n.Ext = nil }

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

// visibleLines is visible_lines.
func visibleLines(n *kit.Node) int {
	return max(1, (n.H-taIns(n, 0)-taIns(n, 2))/taLineHeight(n))
}

// taView is ta_view.
func taView(n *kit.Node, axis int) (first, visible, total int) {
	if axis == 0 {
		t := taSync(kit.RendererOf(n), n)
		return t.scroll, visibleLines(n), t.nlines
	}
	return 0, 1, 1
}

// taSetView is ta_set_view.
func taSetView(n *kit.Node, axis, first int) {
	if axis == 0 {
		taSync(kit.RendererOf(n), n).scroll = first
	}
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

// -- input -------------------------------------------------------------

// taColAt is col_at: the byte offset nearest the pixel on a line.
func taColAt(rd *kit.Renderer, t *textareaData, line int, px float32) int {
	a := t.lines[line]
	b := taLineEnd(t, line)
	prev := float32(0)
	i := a
	for i < b {
		nx := core.StrCursorStepUTF8(t.text, i, core.CursorDirNext, core.CursorJumpNone, true)
		w := rd.TextWidth(t.text[a:min(nx, t.len)], false)
		if px < (prev+w)*0.5 {
			return i
		}
		prev = w
		i = nx
	}
	return b
}

// taOffsetAt is offset_at.
func taOffsetAt(rd *kit.Renderer, n *kit.Node, x, y int) int {
	t := taSync(rd, n)
	line := kit.ClampI((y-n.Y-taIns(n, 0))/taLineHeight(n)+t.scroll, 0, t.nlines-1)
	return taColAt(rd, t, line, float32(x-n.X-taIns(n, 3)))
}

// TextareaIndexAt is BK_textarea_index_at: window coordinates to a byte offset.
func TextareaIndexAt(n *kit.Node, x, y int) int { return taOffsetAt(kit.RendererOf(n), n, x, y) }

// taCaretX is caret_x.
func taCaretX(rd *kit.Renderer, t *textareaData, off int) float32 {
	line := taLineOf(t, off)
	return rd.TextWidth(t.text[t.lines[line]:kit.ClampI(off, t.lines[line], t.len)], false)
}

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

// taBarShown is ta_bar_shown.
func taBarShown(n *kit.Node, t *textareaData) bool {
	return taWraps(n) && t.nlines > visibleLines(n)
}

// taBarRects is ta_bar_rects.
func taBarRects(n *kit.Node, t *textareaData) (track, thumb kit.Rect) {
	pad, bw := taBarPad(), taBarW()
	top := n.Y + pad
	h := max(1, n.H-2*pad)
	vis := visibleLines(n)
	track = kit.R(n.X+n.W-pad-bw, top, bw, h)
	f := float32(h) / float32(max(1, t.nlines))
	th := kit.ClampI(int(kit.Ceil(f*float32(vis))), min(h, kit.IRound(hpx(10))), h)
	ty := kit.ClampI(top+int(kit.Ceil(f*float32(t.scroll))), top, top+h-th)
	thumb = kit.R(track.Xmin, ty, bw, th)
	return track, thumb
}

// taBarTo is ta_bar_to: the thumb follows the mouse at y.
func taBarTo(n *kit.Node, t *textareaData, y int) {
	pad := taBarPad()
	h := max(1, n.H-2*pad)
	rng := max(0, t.nlines-visibleLines(n))
	k := kit.ClampF(float32(y-n.Y-pad)/float32(h), 0, 1)
	t.scroll = kit.ClampI(int(k*float32(rng)+0.5), 0, rng)
	kit.Invalidate(n)
}

// taPress is ta_press.
func taPress(n *kit.Node, e *kit.InputEvent) int {
	rd := kit.RendererOf(n)
	ctx := n.Ctx()
	if ctx != nil && ctx.Focus != n {
		ctx.ImeCommit() // the composition stays in the field being left
		if ctx.Focus != nil && ctx.Focus.Class.CanFinishEdit() {
			ctx.Focus.Class.FinishEdit(ctx.Focus, true)
		}
		ctx.Focus = n
	}
	t := taSync(rd, n)
	t.barDrag = false
	if taBarShown(n, t) { // on the scroller: scroll to the mouse
		track, _ := taBarRects(n, t)
		if e.X >= track.Xmin-taBarPad() {
			t.barDrag = true
			taBarTo(n, t, e.Y)
			return 1
		}
	}
	taMove(t, taOffsetAt(rd, n, e.X, e.Y), kit.EvShift(e))
	t.wantX = taCaretX(rd, t, t.caret)
	kit.Invalidate(n)
	return 1
}

// taDbl is ta_dbl.
func taDbl(n *kit.Node, e *kit.InputEvent) int {
	rd := kit.RendererOf(n)
	t := taSync(rd, n)
	a, b := core.StrCursorStepBoundsUTF8(t.text, taOffsetAt(rd, n, e.X, e.Y))
	t.anchor = a
	t.caret = b
	kit.Invalidate(n)
	return 1
}

// taDrag is ta_drag.
func taDrag(n *kit.Node, e *kit.InputEvent) int {
	rd := kit.RendererOf(n)
	t := taSync(rd, n)
	if t.barDrag {
		taBarTo(n, t, e.Y)
		return 1
	}
	if t.anchor < 0 {
		t.anchor = t.caret
	}
	t.caret = taOffsetAt(rd, n, e.X, e.Y)
	TextareaSee(n, t.caret)
	return 1
}

// taWheel is ta_wheel.
func taWheel(n *kit.Node, e *kit.InputEvent) int {
	t := taSync(kit.RendererOf(n), n)
	ns := kit.ClampI(t.scroll-3*e.Delta, 0, max(0, t.nlines-visibleLines(n)))
	if ns != t.scroll {
		t.scroll = ns
		kit.Invalidate(n)
		return 1
	}
	return 0
}

// taStep is step.
func taStep(t *textareaData, pos int, next, word bool) int {
	dir := core.CursorDirPrev
	if next {
		dir = core.CursorDirNext
	}
	jump := core.CursorJumpNone
	if word {
		jump = core.CursorJumpDelim
	}
	return core.StrCursorStepUTF8(t.text, pos, dir, jump, true)
}

// taKey is ta_key.
func taKey(n *kit.Node, e *kit.InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil || ctx.Focus != n || !n.Enabled() {
		return 0
	}
	rd := kit.RendererOf(n)
	t := taSync(rd, n)
	ks := e.Keysym
	ctrl, shift := kit.EvCtrl(e), kit.EvShift(e)
	a, b, sel := TextareaSelection(n)
	edited, keepX := false, false
	if kit.KeysymIs(ks, "Escape") {
		ctx.Focus = nil
		t.anchor = -1
		kit.Invalidate(n)
		return 1
	}
	if ctrl && kit.KeysymIs(ks, "a") {
		t.anchor = 0
		t.caret = t.len
	} else if ctrl && (kit.KeysymIs(ks, "c") || kit.KeysymIs(ks, "x")) {
		if sel {
			ctx.ClipboardSet(t.text[a:b])
			if kit.KeysymIs(ks, "x") {
				edited = taDeleteSelection(rd, n)
			}
		}
	} else if ctrl && kit.KeysymIs(ks, "v") {
		// C's bk_clipboard_get never returns NULL: an empty paste still
		// records undo and clears the selection
		clip := ctx.ClipboardGet()
		kit.RecordUndo(n, kit.UndoText)
		taDeleteSelection(rd, n)
		taInsertRaw(t, t.caret, clip)
		t.caret += len(clip)
		edited = true
	} else if kit.KeysymIs(ks, "Left") || kit.KeysymIs(ks, "Right") {
		right := kit.KeysymIs(ks, "Right")
		if sel && !shift {
			if right {
				taMove(t, b, false)
			} else {
				taMove(t, a, false)
			}
		} else {
			taMove(t, taStep(t, t.caret, right, ctrl), shift)
		}
	} else if kit.KeysymIs(ks, "Up") || kit.KeysymIs(ks, "Down") || kit.KeysymIs(ks, "Prior") ||
		kit.KeysymIs(ks, "Next") {
		line := taLineOf(t, t.caret)
		d := 0
		if kit.KeysymIs(ks, "Up") {
			d = -1
		} else if kit.KeysymIs(ks, "Down") {
			d = 1
		}
		if d == 0 {
			d = 1
			if kit.KeysymIs(ks, "Prior") {
				d = -1
			}
			d *= visibleLines(n)
		}
		target := kit.ClampI(line+d, 0, t.nlines-1)
		taMove(t, taColAt(rd, t, target, t.wantX), shift)
		keepX = true
	} else if kit.KeysymIs(ks, "Home") {
		if ctrl {
			taMove(t, 0, shift)
		} else {
			taMove(t, t.lines[taLineOf(t, t.caret)], shift)
		}
	} else if kit.KeysymIs(ks, "End") {
		line := taLineOf(t, t.caret)
		// on a wrapped line the end is before the break, or the caret shows on the next line
		end := taLineEnd(t, line)
		if line+1 < t.nlines && t.soft[line+1] && taLineEnd(t, line) > t.lines[line] {
			end--
		}
		if ctrl {
			taMove(t, t.len, shift)
		} else {
			taMove(t, end, shift)
		}
	} else if kit.KeysymIs(ks, "BackSpace") {
		edited = taDeleteSelection(rd, n)
		if !edited && t.caret > 0 {
			kit.RecordUndo(n, kit.UndoText)
			start := taStep(t, t.caret, false, ctrl)
			taDeleteRaw(t, start, t.caret)
			t.caret = start
			edited = true
		}
	} else if kit.KeysymIs(ks, "Delete") {
		edited = taDeleteSelection(rd, n)
		if !edited && t.caret < t.len {
			kit.RecordUndo(n, kit.UndoText)
			taDeleteRaw(t, t.caret, taStep(t, t.caret, true, ctrl))
			edited = true
		}
	} else if kit.KeysymIs(ks, "Return") || kit.KeysymIs(ks, "KP_Enter") ||
		kit.KeysymIs(ks, "Tab") || (e.Text != "" && e.Text[0] >= 0x20 && !ctrl) {
		ins := e.Text
		if kit.KeysymIs(ks, "Tab") {
			ins = "    "
		} else if kit.KeysymIs(ks, "Return") || kit.KeysymIs(ks, "KP_Enter") {
			ins = "\n"
		}
		kit.RecordUndo(n, kit.UndoText)
		taDeleteSelection(rd, n)
		taInsertRaw(t, t.caret, ins)
		t.caret += len(ins)
		t.anchor = -1
		edited = true
	} else {
		return 0
	}
	if !keepX {
		taReindex(rd, n)
		t.wantX = taCaretX(rd, t, t.caret)
	}
	if edited {
		taChanged(rd, n)
	}
	TextareaSee(n, t.caret)
	return 1
}

// taCursorAt is ta_cursor.
func taCursorAt(n *kit.Node, x, y int) int { return kit.CursorText }

// taFinish is ta_finish.
func taFinish(n *kit.Node, confirm bool) {
	taSync(kit.RendererOf(n), n).anchor = -1
	kit.Invalidate(n)
}

// taMeasure is ta_measure.
func taMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return 12 * kit.Unit(), n.Rows*taLineH() + kit.Pad()
}

// -- drawing -----------------------------------------------------------

// taTextF is bk_text_f: widget text in float color.
func taTextF(rd *kit.Renderer, x, baseline float32, s string, c [4]float32) {
	if s == "" || c[3] <= 0 {
		return
	}
	rd.R.SetFont(kit.FontFamily(), 0)
	px := kit.FloorF(x + 0.5)
	py := kit.FloorF(baseline + 0.5)
	shadow := 0
	if kit.TextShadow() {
		shadow = rd.Shadow
	}
	if shadow == 1 {
		sc := [4]float32{0, 0, 0, 0.5 * c[3]}
		rd.R.DrawText(px, py+1, s, rd.FontSize(), sc)
	} else if shadow == 3 {
		k := [3]float32{1, 2, 1}
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				sc := [4]float32{0, 0, 0, 0.5 * c[3] * k[dx+1] * k[dy+1] / 16}
				rd.R.DrawText(px+float32(dx), py+1+float32(dy), s, rd.FontSize(), sc)
			}
		}
	}
	rd.R.DrawText(px, py, s, rd.FontSize(), c)
}

// taDrawLineSpans is draw_line_spans: span backgrounds, then the text
// split at span boundaries (later spans win).
func taDrawLineSpans(rd *kit.Renderer, t *textareaData, a, b int, x float32, line *kit.Rect, def [4]uint8) {
	a = kit.ClampI(a, 0, t.len)
	b = kit.ClampI(b, 0, t.len)
	for i := range t.spans { // backgrounds first
		s := &t.spans[i]
		s0 := kit.ClampI(max(s.Start, a), 0, t.len)
		s1 := kit.ClampI(min(s.End, b), 0, t.len)
		if s.HasBg && s1 > s0 {
			sx := x + rd.TextWidth(t.text[a:s0], false)
			rd.FillF(sx, float32(line.Ymin), rd.TextWidth(t.text[s0:s1], false), float32(line.H()), s.Bg)
		}
	}
	base := rd.TextBaseline(*line)
	pos := a
	for pos < b {
		next := b
		var col *[4]float32
		for i := range t.spans {
			s := &t.spans[i]
			if s.Start <= pos && s.End > pos {
				if s.HasFg {
					col = &s.Fg
				}
				next = min(next, s.End)
			} else if s.Start > pos {
				next = min(next, s.Start)
			}
		}
		if next <= pos { // a malformed span would stall the walk
			next = b
		}
		sx := x + rd.TextWidth(t.text[a:pos], false)
		if col != nil {
			taTextF(rd, sx, base, t.text[pos:min(next, b)], *col)
		} else {
			rd.TextOut(sx, base, t.text[pos:min(next, b)], def, false)
		}
		pos = next
	}
}

// taDrawCaretLine is draw_caret_line: the caret's line with an IME
// composition, the composite underlined.
func taDrawCaretLine(rd *kit.Renderer, n *kit.Node, a, b int, x float32, line *kit.Rect, def [4]uint8) {
	t := taData(n)
	c := &t.ime
	caret := kit.ClampI(t.caret, a, t.len)
	cx := x + rd.TextWidth(t.text[a:caret], false)
	taDrawLineSpans(rd, t, a, caret, x, line, def)
	rd.TextOut(cx, rd.TextBaseline(*line), c.Text, def, false)
	taDrawLineSpans(rd, t, caret, b, cx+rd.TextWidth(c.Text, false), line, def)
	rd.ImeDrawUnderline(c, cx, float32(line.Ymax), float32(line.W()), def, false)
}

// taDraw is ta_draw.
func taDraw(rd *kit.Renderer, n *kit.Node) {
	t := taSync(rd, n)
	ctx := n.Ctx()
	focused := ctx != nil && ctx.Focus == n
	r := kit.NodeRect(n)
	st := 0
	if !n.Enabled() {
		st = kit.STDisabled
	} else if n.Hovered() {
		st = kit.STHover
	}
	if focused {
		st = kit.STSelect
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Textfield, st)
	rd.WidgetTextbut(&w, r, st, n.Corners)
	p := kit.Pad()
	lh := taLineH()
	rd.ClipPush(n.X+2, n.Y+2, n.W-4, n.H-4)
	t.scroll = kit.ClampI(t.scroll, 0, max(0, t.nlines-1))
	a, b, sel := TextareaSelection(n)
	x0 := float32(n.X + p)
	for line := t.scroll; line < t.nlines; line++ {
		y := n.Y + p/2 + (line-t.scroll)*lh
		if y > n.Y+n.H {
			break
		}
		la, lb := t.lines[line], taLineEnd(t, line)
		if sel && a < lb+1 && b > la { // selection on this line
			s0 := max(a, la)
			s1 := min(b, lb)
			sx := x0 + rd.TextWidth(t.text[la:s0], false)
			sw := rd.TextWidth(t.text[s0:s1], false)
			if b > lb && taLineHardEnd(t, line) {
				sw += rd.FontSize() * 0.4 // the newline
			}
			rd.Fill(sx, float32(y), sw, float32(lh), rd.Theme.Selection)
		}
		lr := kit.R(n.X, y, n.W, lh)
		if focused && len(t.ime.Text) > 0 && t.caret >= la && t.caret <= lb {
			taDrawCaretLine(rd, n, la, lb, x0, &lr, w.Text)
		} else {
			taDrawLineSpans(rd, t, la, lb, x0, &lr, w.Text)
		}
		if focused && t.caret >= la && t.caret <= lb {
			caret := kit.ClampI(t.caret, la, t.len)
			cx := x0 + rd.TextWidth(t.text[la:caret], false) + rd.ImeCaretOffset(&t.ime, false)
			rd.Fill(kit.FloorF(cx), float32(y)+1, max(1, kit.FloorF(0.1*float32(kit.Unit())+0.5)),
				float32(lh)-2, rd.Theme.Cursor)
			kit.ImeSetCandidate(&t.ime, n.X, y+lh+1) // the caret line's lower edge
			kit.ImeSetCaret(&t.ime, int(kit.FloorF(cx)), y,
				max(1, int(kit.FloorF(0.1*float32(kit.Unit())+0.5))), lh)
		}
	}
	rd.ClipPop()
	// the visible scroller is bk_textarea_html_draw's (the HTML look), deferred
}

// The textarea class (bk_cls_textarea).
type textareaBehaviour struct{}

func (textareaBehaviour) ClassName() string { return "textarea" }
func (textareaBehaviour) Init(n *kit.Node)  { taInit(n) }
func (textareaBehaviour) Free(n *kit.Node)  { taFree(n) }
func (textareaBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return taMeasure(rd, n)
}
func (textareaBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { taDraw(rd, n) }
func (textareaBehaviour) Press(n *kit.Node, e *kit.InputEvent) int {
	return taPress(n, e)
}
func (textareaBehaviour) Dbl(n *kit.Node, e *kit.InputEvent) int { return taDbl(n, e) }
func (textareaBehaviour) Drag(n *kit.Node, e *kit.InputEvent) int {
	return taDrag(n, e)
}
func (textareaBehaviour) Wheel(n *kit.Node, e *kit.InputEvent) int {
	return taWheel(n, e)
}
func (textareaBehaviour) Key(n *kit.Node, e *kit.InputEvent) int { return taKey(n, e) }
func (textareaBehaviour) SetNum(n *kit.Node, key string, v float64) bool {
	return taSetNum(n, key, v)
}
func (textareaBehaviour) GetStr(n *kit.Node, key string) (string, bool) {
	if key != "value" {
		return "", false
	}
	return TextareaText(n), true
}
func (textareaBehaviour) SetStr(n *kit.Node, key, v string) bool {
	if key != "value" {
		return false
	}
	return TextareaSetText(n, v)
}
func (textareaBehaviour) Ime(n *kit.Node) *kit.ImeComp {
	if t := taData(n); t != nil {
		return &t.ime
	}
	return nil
}
func (textareaBehaviour) DeleteSelection(n *kit.Node) bool { return TextareaDeleteSelection(n) }
func (textareaBehaviour) DeleteSurrounding(n *kit.Node, before, after int) bool {
	return TextareaDeleteSurrounding(n, before, after)
}
func (textareaBehaviour) CursorAt(n *kit.Node, x, y int) int { return taCursorAt(n, x, y) }
func (textareaBehaviour) FinishEdit(n *kit.Node, confirm bool) {
	taFinish(n, confirm)
}
func (textareaBehaviour) View(n *kit.Node, axis int) (first, visible, total int) {
	return taView(n, axis)
}
func (textareaBehaviour) SetView(n *kit.Node, axis, first int) { taSetView(n, axis, first) }

var textareaClass = kit.NewClass(textareaBehaviour{}, kit.ClassMeta{
	A11yRole: kit.RoleMultilineTextInput, Flags: kit.ClsInteractive | kit.ClsDrags,
	Caps: kit.CapMultilineInput, Cursor: kit.CursorText,
})

func init() {
	kit.RegisterClass(textareaClass)
}

// taSetNum is ta_set_num.
func taSetNum(n *kit.Node, key string, v float64) bool {
	rd := kit.RendererOf(n)
	t := taSync(rd, n)
	switch {
	case key == "rows":
		n.Rows = int(v)
		t.rowsSet = true
		n.Relayout()
		return true
	case strings.HasPrefix(key, "pad_") && len(key) == 5 && strings.IndexByte("trbl", key[4]) >= 0:
		// CSS padding, in CSS px
		t.pad[strings.IndexByte("trbl", key[4])] = float32(v)
		n.NatGen = 0
		taReindex(rd, n)
		n.Relayout()
		kit.Invalidate(n)
		return true
	case key == "max_h": // CSS px
		t.maxH = float32(v)
		n.NatGen = 0
		n.Relayout()
		return true
	case key == "measure_w": // the width a following natural size is asked for
		t.measureW = int(v)
		n.Stale()
		return true
	case key == "wrap": // 0: the browser look's wrap="off"
		nowrap := v == 0
		if t.nowrap != nowrap {
			t.nowrap = nowrap
			taReindex(rd, n)
			kit.Invalidate(n)
		}
		return true
	case key == "grow": // field-sizing: content
		grow := v != 0
		if t.grow != grow {
			t.grow = grow
			taReindex(rd, n)
			n.Relayout()
		}
		return true
	}
	return false
}
