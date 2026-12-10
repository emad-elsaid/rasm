// Multi-line text areas: a UTF-8 buffer with caret, selection, colored
// spans (tags), wrapping, vertical scrolling and editing keys.
// Faithful port of upstream kit/intern/kit_textarea.c's TAData, line
// breaking, input, drawing and the BK_textarea_* helpers.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"strings"

	"github.com/emad-elsaid/bui-go/core"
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
	rowsSet   bool    // "rows" was given (the browser look defaults to 2)
	ime       ImeComp // the IME composition at the caret
}

// taLineH is the C's line_h.
func taLineH() int { return IRound(0.8 * float32(Unit())) }

// taLineHeight is ta_line_h. The HTML look's 15px lines are deferred.
func taLineHeight(n *Node) int { return taLineH() }

// taPadX is ta_pad_x. The HTML branch is deferred.
func taPadX(n *Node) int { return Pad() }

// taPadY is ta_pad_y. The HTML branch is deferred.
func taPadY(n *Node) int { return Pad() / 2 }

// taIns is ta_ins: the text's inset on a side (0 top, 1 right, 2 bottom, 3 left).
func taIns(n *Node, side int) int {
	t := taData(n)
	base := taPadY(n)
	if side&1 != 0 {
		base = taPadX(n)
	}
	if t.grow {
		base += IRound(hpx(t.pad[side]))
	}
	return base
}

// hpx is bk_hpx: CSS px to device px.
func hpx(css float32) float32 { return css * settingsNow().scale }

// taData is TAR(n).
func taData(n *Node) *textareaData {
	t, _ := n.Ext.(*textareaData)
	return t
}

// taSplit is ta_split: the text as visual lines. With store, the line
// starts and whether each continues the line before are kept.
func (rd *Renderer) taSplit(n *Node, t *textareaData, wrapPx int, store bool) int {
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
func taWraps(n *Node) bool {
	t := taData(n)
	return t.grow || (n.Flags&NFHTML != 0 && !t.nowrap)
}

// taWrapPx is ta_wrap_px: the width the text may use (0: no wrapping).
func taWrapPx(n *Node, w int) int {
	if taWraps(n) && w > 0 {
		return max(1, w-taIns(n, 1)-taIns(n, 3))
	}
	return 0
}

// taBarW is ta_bar_w.
func taBarW() int { return max(2, IRound(hpx(5))) }

// taBarPad is ta_bar_pad.
func taBarPad() int { return max(1, IRound(hpx(2))) }

// taReindex is ta_reindex.
func (rd *Renderer) taReindex(n *Node) {
	t := taData(n)
	wrap := taWrapPx(n, n.W)
	t.wrappedPx = wrap
	t.wrappedH = n.H
	t.nlines = rd.taSplit(n, t, wrap, true)
	if wrap > 0 && n.H > 0 && t.nlines > visibleLines(n) {
		// the scroller takes its width from the text
		t.nlines = rd.taSplit(n, t, max(1, wrap-taBarW()-taBarPad()), true)
	}
}

// taSync is ta_sync: the data with the lines wrapped for the current width.
func (rd *Renderer) taSync(n *Node) *textareaData {
	t := taData(n)
	wrap := taWrapPx(n, n.W)
	if wrap != t.wrappedPx || (wrap > 0 && t.wrappedH != n.H) {
		rd.taReindex(n)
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
func taInit(n *Node) {
	t := &textareaData{anchor: -1}
	n.Ext = t
	RendererOf(n).taReindex(n)
	n.Rows = 8
}

// taFree is ta_free.
func taFree(n *Node) { n.Ext = nil }

// taChanged is ta_changed.
func (rd *Renderer) taChanged(n *Node) {
	rd.taReindex(n)
	invalidate(n)
	t := rd.taSync(n)
	Emit(n, EvChange, nil, float64(t.caret), 0)
}

// taInsertRaw is ta_insert_raw: spans stay attached to their text.
func taInsertRaw(t *textareaData, off int, s string) {
	n := len(s)
	off = ClampI(off, 0, t.len)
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
	a = ClampI(a, 0, t.len)
	b = ClampI(b, a, t.len)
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
func TextareaInsert(n *Node, off int, text string) {
	rd := RendererOf(n)
	t := rd.taSync(n)
	taInsertRaw(t, off, text)
	if t.caret >= off {
		t.caret += len(text)
	}
	t.anchor = -1
	rd.taReindex(n)
	invalidate(n)
}

// TextareaDelete is BK_textarea_delete.
func TextareaDelete(n *Node, a, b int) {
	rd := RendererOf(n)
	t := rd.taSync(n)
	taDeleteRaw(t, a, b)
	if t.caret > a {
		t.caret = max(a, t.caret-(b-a))
	}
	t.anchor = -1
	rd.taReindex(n)
	invalidate(n)
}

// TextareaCaret is BK_textarea_caret.
func TextareaCaret(n *Node) int { return RendererOf(n).taSync(n).caret }

// TextareaSetCaret is BK_textarea_set_caret.
func TextareaSetCaret(n *Node, off int) {
	t := RendererOf(n).taSync(n)
	t.caret = ClampI(off, 0, t.len)
	t.anchor = -1
	invalidate(n)
}

// TextareaSelection is BK_textarea_selection.
func TextareaSelection(n *Node) (start, end int, ok bool) {
	t := RendererOf(n).taSync(n)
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
func TextareaSetSelection(n *Node, a, b int) {
	t := RendererOf(n).taSync(n)
	t.anchor = ClampI(a, 0, t.len)
	t.caret = ClampI(b, 0, t.len)
	invalidate(n)
}

// TextareaSetSpans is BK_textarea_set_spans.
func TextareaSetSpans(n *Node, spans []TextSpan) {
	t := RendererOf(n).taSync(n)
	t.spans = append([]TextSpan(nil), spans...)
	invalidate(n)
}

// visibleLines is visible_lines.
func visibleLines(n *Node) int {
	return max(1, (n.H-taIns(n, 0)-taIns(n, 2))/taLineHeight(n))
}

// taView is ta_view.
func taView(n *Node, axis int) (first, visible, total int) {
	if axis == 0 {
		t := RendererOf(n).taSync(n)
		return t.scroll, visibleLines(n), t.nlines
	}
	return 0, 1, 1
}

// taSetView is ta_set_view.
func taSetView(n *Node, axis, first int) {
	if axis == 0 {
		RendererOf(n).taSync(n).scroll = first
	}
}

// TextareaSee is BK_textarea_see: scroll so the offset shows.
func TextareaSee(n *Node, off int) {
	t := RendererOf(n).taSync(n)
	line := taLineOf(t, ClampI(off, 0, t.len))
	vis := visibleLines(n)
	if line < t.scroll {
		t.scroll = line
	} else if line >= t.scroll+vis {
		t.scroll = line - vis + 1
	}
	invalidate(n)
}

// TextareaSetText is bk_textarea_set_text ("value").
func TextareaSetText(n *Node, s string) bool {
	rd := RendererOf(n)
	t := rd.taSync(n)
	taDeleteRaw(t, 0, t.len)
	t.spans = nil
	taInsertRaw(t, 0, s)
	t.caret = min(t.caret, t.len)
	t.anchor = -1
	rd.taReindex(n)
	invalidate(n)
	return true
}

// TextareaText is bk_textarea_text.
func TextareaText(n *Node) string { return RendererOf(n).taSync(n).text }

// -- input -------------------------------------------------------------

// taColAt is col_at: the byte offset nearest the pixel on a line.
func (rd *Renderer) taColAt(t *textareaData, line int, px float32) int {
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
func (rd *Renderer) taOffsetAt(n *Node, x, y int) int {
	t := rd.taSync(n)
	line := ClampI((y-n.Y-taIns(n, 0))/taLineHeight(n)+t.scroll, 0, t.nlines-1)
	return rd.taColAt(t, line, float32(x-n.X-taIns(n, 3)))
}

// TextareaIndexAt is BK_textarea_index_at: window coordinates to a byte offset.
func TextareaIndexAt(n *Node, x, y int) int { return RendererOf(n).taOffsetAt(n, x, y) }

// taCaretX is caret_x.
func (rd *Renderer) taCaretX(t *textareaData, off int) float32 {
	line := taLineOf(t, off)
	return rd.TextWidth(t.text[t.lines[line]:ClampI(off, t.lines[line], t.len)], false)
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
	t.caret = ClampI(to, 0, t.len)
}

// taDeleteSelection is delete_selection.
func (rd *Renderer) taDeleteSelection(n *Node) bool {
	a, b, ok := TextareaSelection(n)
	if !ok {
		return false
	}
	recordUndo(n, UndoText)
	t := rd.taSync(n)
	taDeleteRaw(t, a, b)
	t.caret = a
	t.anchor = -1
	return true
}

// TextareaDeleteSelection is bk_textarea_delete_selection.
func TextareaDeleteSelection(n *Node) bool {
	rd := RendererOf(n)
	if rd.taDeleteSelection(n) {
		rd.taReindex(n)
		return true
	}
	return false
}

// taBarShown is ta_bar_shown.
func taBarShown(n *Node, t *textareaData) bool {
	return taWraps(n) && t.nlines > visibleLines(n)
}

// taBarRects is ta_bar_rects.
func taBarRects(n *Node, t *textareaData) (track, thumb Rect) {
	pad, bw := taBarPad(), taBarW()
	top := n.Y + pad
	h := max(1, n.H-2*pad)
	vis := visibleLines(n)
	track = R(n.X+n.W-pad-bw, top, bw, h)
	f := float32(h) / float32(max(1, t.nlines))
	th := ClampI(int(ceil(f*float32(vis))), min(h, IRound(hpx(10))), h)
	ty := ClampI(top+int(ceil(f*float32(t.scroll))), top, top+h-th)
	thumb = R(track.Xmin, ty, bw, th)
	return track, thumb
}

// taBarTo is ta_bar_to: the thumb follows the mouse at y.
func taBarTo(n *Node, t *textareaData, y int) {
	pad := taBarPad()
	h := max(1, n.H-2*pad)
	rng := max(0, t.nlines-visibleLines(n))
	k := ClampF(float32(y-n.Y-pad)/float32(h), 0, 1)
	t.scroll = ClampI(int(k*float32(rng)+0.5), 0, rng)
	invalidate(n)
}

// taPress is ta_press.
func taPress(n *Node, e *InputEvent) int {
	rd := RendererOf(n)
	ctx := n.Ctx()
	if ctx != nil && ctx.Focus != n {
		ctx.ImeCommit() // the composition stays in the field being left
		if ctx.Focus != nil && ctx.Focus.Class.CanFinishEdit() {
			ctx.Focus.Class.FinishEdit(ctx.Focus, true)
		}
		ctx.Focus = n
	}
	t := rd.taSync(n)
	t.barDrag = false
	if taBarShown(n, t) { // on the scroller: scroll to the mouse
		track, _ := taBarRects(n, t)
		if e.X >= track.Xmin-taBarPad() {
			t.barDrag = true
			taBarTo(n, t, e.Y)
			return 1
		}
	}
	taMove(t, rd.taOffsetAt(n, e.X, e.Y), EvShift(e))
	t.wantX = rd.taCaretX(t, t.caret)
	invalidate(n)
	return 1
}

// taDbl is ta_dbl.
func taDbl(n *Node, e *InputEvent) int {
	rd := RendererOf(n)
	t := rd.taSync(n)
	a, b := core.StrCursorStepBoundsUTF8(t.text, rd.taOffsetAt(n, e.X, e.Y))
	t.anchor = a
	t.caret = b
	invalidate(n)
	return 1
}

// taDrag is ta_drag.
func taDrag(n *Node, e *InputEvent) int {
	rd := RendererOf(n)
	t := rd.taSync(n)
	if t.barDrag {
		taBarTo(n, t, e.Y)
		return 1
	}
	if t.anchor < 0 {
		t.anchor = t.caret
	}
	t.caret = rd.taOffsetAt(n, e.X, e.Y)
	TextareaSee(n, t.caret)
	return 1
}

// taWheel is ta_wheel.
func taWheel(n *Node, e *InputEvent) int {
	t := RendererOf(n).taSync(n)
	ns := ClampI(t.scroll-3*e.Delta, 0, max(0, t.nlines-visibleLines(n)))
	if ns != t.scroll {
		t.scroll = ns
		invalidate(n)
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
func taKey(n *Node, e *InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil || ctx.Focus != n || !n.Enabled() {
		return 0
	}
	rd := RendererOf(n)
	t := rd.taSync(n)
	ks := e.Keysym
	ctrl, shift := EvCtrl(e), EvShift(e)
	a, b, sel := TextareaSelection(n)
	edited, keepX := false, false
	if KeysymIs(ks, "Escape") {
		ctx.Focus = nil
		t.anchor = -1
		invalidate(n)
		return 1
	}
	if ctrl && KeysymIs(ks, "a") {
		t.anchor = 0
		t.caret = t.len
	} else if ctrl && (KeysymIs(ks, "c") || KeysymIs(ks, "x")) {
		if sel {
			ctx.clipboardSet(t.text[a:b])
			if KeysymIs(ks, "x") {
				edited = rd.taDeleteSelection(n)
			}
		}
	} else if ctrl && KeysymIs(ks, "v") {
		// C's bk_clipboard_get never returns NULL: an empty paste still
		// records undo and clears the selection
		clip := ctx.clipboardGet()
		recordUndo(n, UndoText)
		rd.taDeleteSelection(n)
		taInsertRaw(t, t.caret, clip)
		t.caret += len(clip)
		edited = true
	} else if KeysymIs(ks, "Left") || KeysymIs(ks, "Right") {
		right := KeysymIs(ks, "Right")
		if sel && !shift {
			if right {
				taMove(t, b, false)
			} else {
				taMove(t, a, false)
			}
		} else {
			taMove(t, taStep(t, t.caret, right, ctrl), shift)
		}
	} else if KeysymIs(ks, "Up") || KeysymIs(ks, "Down") || KeysymIs(ks, "Prior") ||
		KeysymIs(ks, "Next") {
		line := taLineOf(t, t.caret)
		d := 0
		if KeysymIs(ks, "Up") {
			d = -1
		} else if KeysymIs(ks, "Down") {
			d = 1
		}
		if d == 0 {
			d = 1
			if KeysymIs(ks, "Prior") {
				d = -1
			}
			d *= visibleLines(n)
		}
		target := ClampI(line+d, 0, t.nlines-1)
		taMove(t, rd.taColAt(t, target, t.wantX), shift)
		keepX = true
	} else if KeysymIs(ks, "Home") {
		if ctrl {
			taMove(t, 0, shift)
		} else {
			taMove(t, t.lines[taLineOf(t, t.caret)], shift)
		}
	} else if KeysymIs(ks, "End") {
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
	} else if KeysymIs(ks, "BackSpace") {
		edited = rd.taDeleteSelection(n)
		if !edited && t.caret > 0 {
			recordUndo(n, UndoText)
			start := taStep(t, t.caret, false, ctrl)
			taDeleteRaw(t, start, t.caret)
			t.caret = start
			edited = true
		}
	} else if KeysymIs(ks, "Delete") {
		edited = rd.taDeleteSelection(n)
		if !edited && t.caret < t.len {
			recordUndo(n, UndoText)
			taDeleteRaw(t, t.caret, taStep(t, t.caret, true, ctrl))
			edited = true
		}
	} else if KeysymIs(ks, "Return") || KeysymIs(ks, "KP_Enter") ||
		KeysymIs(ks, "Tab") || (e.Text != "" && e.Text[0] >= 0x20 && !ctrl) {
		ins := e.Text
		if KeysymIs(ks, "Tab") {
			ins = "    "
		} else if KeysymIs(ks, "Return") || KeysymIs(ks, "KP_Enter") {
			ins = "\n"
		}
		recordUndo(n, UndoText)
		rd.taDeleteSelection(n)
		taInsertRaw(t, t.caret, ins)
		t.caret += len(ins)
		t.anchor = -1
		edited = true
	} else {
		return 0
	}
	if !keepX {
		rd.taReindex(n)
		t.wantX = rd.taCaretX(t, t.caret)
	}
	if edited {
		rd.taChanged(n)
	}
	TextareaSee(n, t.caret)
	return 1
}

// taCursorAt is ta_cursor.
func taCursorAt(n *Node, x, y int) int { return CursorText }

// taFinish is ta_finish.
func taFinish(n *Node, confirm bool) {
	RendererOf(n).taSync(n).anchor = -1
	invalidate(n)
}

// taMeasure is ta_measure.
func (rd *Renderer) taMeasure(n *Node) (int, int) {
	return 12 * Unit(), n.Rows*taLineH() + Pad()
}

// -- drawing -----------------------------------------------------------

// taTextF is bk_text_f: widget text in float color.
func (rd *Renderer) taTextF(x, baseline float32, s string, c [4]float32) {
	if s == "" || c[3] <= 0 {
		return
	}
	rd.R.SetFont(settingsNow().fontFamily, 0)
	px := FloorF(x + 0.5)
	py := FloorF(baseline + 0.5)
	shadow := 0
	if TextShadow() {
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
func (rd *Renderer) taDrawLineSpans(t *textareaData, a, b int, x float32, line *Rect, def [4]uint8) {
	a = ClampI(a, 0, t.len)
	b = ClampI(b, 0, t.len)
	for i := range t.spans { // backgrounds first
		s := &t.spans[i]
		s0 := ClampI(max(s.Start, a), 0, t.len)
		s1 := ClampI(min(s.End, b), 0, t.len)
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
			rd.taTextF(sx, base, t.text[pos:min(next, b)], *col)
		} else {
			rd.TextOut(sx, base, t.text[pos:min(next, b)], def, false)
		}
		pos = next
	}
}

// taDrawCaretLine is draw_caret_line: the caret's line with an IME
// composition, the composite underlined.
func (rd *Renderer) taDrawCaretLine(n *Node, a, b int, x float32, line *Rect, def [4]uint8) {
	t := taData(n)
	c := &t.ime
	caret := ClampI(t.caret, a, t.len)
	cx := x + rd.TextWidth(t.text[a:caret], false)
	rd.taDrawLineSpans(t, a, caret, x, line, def)
	rd.TextOut(cx, rd.TextBaseline(*line), c.Text, def, false)
	rd.taDrawLineSpans(t, caret, b, cx+rd.TextWidth(c.Text, false), line, def)
	rd.imeDrawUnderline(c, cx, float32(line.Ymax), float32(line.W()), def, false)
}

// taDraw is ta_draw.
func (rd *Renderer) taDraw(n *Node) {
	t := rd.taSync(n)
	ctx := n.Ctx()
	focused := ctx != nil && ctx.Focus == n
	r := NodeRect(n)
	st := 0
	if !n.Enabled() {
		st = STDisabled
	} else if n.Hovered() {
		st = STHover
	}
	if focused {
		st = STSelect
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Textfield, st)
	rd.WidgetTextbut(&w, r, st, n.Corners)
	p := Pad()
	lh := taLineH()
	rd.ClipPush(n.X+2, n.Y+2, n.W-4, n.H-4)
	t.scroll = ClampI(t.scroll, 0, max(0, t.nlines-1))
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
		lr := R(n.X, y, n.W, lh)
		if focused && len(t.ime.Text) > 0 && t.caret >= la && t.caret <= lb {
			rd.taDrawCaretLine(n, la, lb, x0, &lr, w.Text)
		} else {
			rd.taDrawLineSpans(t, la, lb, x0, &lr, w.Text)
		}
		if focused && t.caret >= la && t.caret <= lb {
			caret := ClampI(t.caret, la, t.len)
			cx := x0 + rd.TextWidth(t.text[la:caret], false) + rd.imeCaretOffset(&t.ime, false)
			rd.Fill(FloorF(cx), float32(y)+1, max(1, FloorF(0.1*float32(Unit())+0.5)),
				float32(lh)-2, rd.Theme.Cursor)
			imeSetCandidate(&t.ime, n.X, y+lh+1) // the caret line's lower edge
		}
	}
	rd.ClipPop()
	// the visible scroller is bk_textarea_html_draw's (the HTML look), deferred
}

// The textarea class (bk_cls_textarea).
type textareaBehaviour struct{}

func (textareaBehaviour) ClassName() string                        { return "textarea" }
func (textareaBehaviour) Init(n *Node)                             { taInit(n) }
func (textareaBehaviour) Free(n *Node)                             { taFree(n) }
func (textareaBehaviour) Measure(rd *Renderer, n *Node) (int, int) { return rd.taMeasure(n) }
func (textareaBehaviour) Draw(rd *Renderer, n *Node)               { rd.taDraw(n) }
func (textareaBehaviour) Press(n *Node, e *InputEvent) int         { return taPress(n, e) }
func (textareaBehaviour) Dbl(n *Node, e *InputEvent) int           { return taDbl(n, e) }
func (textareaBehaviour) Drag(n *Node, e *InputEvent) int          { return taDrag(n, e) }
func (textareaBehaviour) Wheel(n *Node, e *InputEvent) int         { return taWheel(n, e) }
func (textareaBehaviour) Key(n *Node, e *InputEvent) int           { return taKey(n, e) }
func (textareaBehaviour) SetNum(n *Node, key string, v float64) bool {
	return taSetNum(n, key, v)
}
func (textareaBehaviour) CursorAt(n *Node, x, y int) int { return taCursorAt(n, x, y) }
func (textareaBehaviour) FinishEdit(n *Node, confirm bool) {
	taFinish(n, confirm)
}
func (textareaBehaviour) View(n *Node, axis int) (first, visible, total int) {
	return taView(n, axis)
}
func (textareaBehaviour) SetView(n *Node, axis, first int) { taSetView(n, axis, first) }

var textareaClass = NewClass(textareaBehaviour{}, ClassMeta{
	A11yRole: RoleMultilineTextInput, Flags: ClsInteractive | ClsDrags,
	Caps: CapMultilineInput, Cursor: CursorText,
})

func init() {
	RegisterClass(textareaClass)
}

// taSetNum is ta_set_num.
func taSetNum(n *Node, key string, v float64) bool {
	rd := RendererOf(n)
	t := rd.taSync(n)
	switch {
	case key == "rows":
		n.Rows = int(v)
		t.rowsSet = true
		relayout(n)
		return true
	case strings.HasPrefix(key, "pad_") && len(key) == 5 && strings.IndexByte("trbl", key[4]) >= 0:
		// CSS padding, in CSS px
		t.pad[strings.IndexByte("trbl", key[4])] = float32(v)
		n.NatGen = 0
		rd.taReindex(n)
		relayout(n)
		invalidate(n)
		return true
	case key == "max_h": // CSS px
		t.maxH = float32(v)
		n.NatGen = 0
		relayout(n)
		return true
	case key == "measure_w": // the width a following natural size is asked for
		t.measureW = int(v)
		stale(n)
		return true
	case key == "wrap": // 0: the browser look's wrap="off"
		nowrap := v == 0
		if t.nowrap != nowrap {
			t.nowrap = nowrap
			rd.taReindex(n)
			invalidate(n)
		}
		return true
	case key == "grow": // field-sizing: content
		grow := v != 0
		if t.grow != grow {
			t.grow = grow
			rd.taReindex(n)
			relayout(n)
		}
		return true
	}
	return false
}
