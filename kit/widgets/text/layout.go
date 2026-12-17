// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"github.com/emad-elsaid/bui-go/core"
	"github.com/emad-elsaid/bui-go/kit"
)

// Approximate Blender's fontstyle_height_max with Inter's 1.2 em line pitch.
func taLineH(n *kit.Node) int {
	return max(1, kit.IRound(1.2*kit.RendererOf(n).FontSize()))
}

// taPadX is ta_pad_x. The HTML branch is deferred.
func taPadX(n *kit.Node) int {
	return kit.RendererOf(n).Pad()
}

// Blender's textbox_vertical_padding centers the first line in one widget unit.
func taPadY(n *kit.Node) int {
	return max(0, kit.RendererOf(n).Unit()-taLineH(n))
}

// taIns is ta_ins: the text's inset on a side (0 top, 1 right, 2 bottom, 3 left).
func taIns(n *kit.Node, side int) int {
	t := taData(n)
	var base int

	switch side {
	case 1, 3:
		base = taPadX(n)
	case 0:
		base = (taPadY(n) + 1) / 2
	default:
		base = taPadY(n) / 2
	}
	if t.grow {
		base += kit.IRound(hpx(kit.RendererOf(n), t.pad[side]))
	}

	return base
}

// hpx is bk_hpx: CSS px to device px.
func hpx(rd *kit.Renderer, css float32) float32 {
	return css * rd.Scale()
}

func taWrapEnd(rd *kit.Renderer, t *textareaData, start, b, wrapPx int) int {
	if wrapPx <= 0 || b <= start || !(rd.TextWidth(t.text[start:b], false) > float32(wrapPx)) {
		return b
	}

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
		return afterSpace
	}

	return i
}

// taSplit counts visual lines and optionally records their starts and soft wraps.
func taSplit(rd *kit.Renderer, t *textareaData, wrapPx int, store bool) int {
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
			end := taWrapEnd(rd, t, start, b, wrapPx)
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
func taBarW(n *kit.Node) int {
	return max(2, kit.IRound(hpx(kit.RendererOf(n), 5)))
}

// taBarPad is ta_bar_pad.
func taBarPad(n *kit.Node) int {
	return max(1, kit.IRound(hpx(kit.RendererOf(n), 2)))
}

// taReindex is ta_reindex.
func taReindex(rd *kit.Renderer, n *kit.Node) {
	t := taData(n)
	wrap := taWrapPx(n, n.W)
	t.wrappedPx = wrap
	t.wrappedH = n.H
	t.wrappedMode = kit.TextMode()
	t.nlines = taSplit(rd, t, wrap, true)
	if wrap > 0 && n.H > 0 && t.nlines > visibleLines(n) {
		// the scroller takes its width from the text
		t.nlines = taSplit(rd, t, max(1, wrap-taBarW(n)-taBarPad(n)), true)
	}
}

// taSync is ta_sync: the data with the lines wrapped for the current width.
func taSync(rd *kit.Renderer, n *kit.Node) *textareaData {
	t := taData(n)
	wrap := taWrapPx(n, n.W)
	if wrap != t.wrappedPx || (wrap > 0 && (t.wrappedH != n.H || t.wrappedMode != kit.TextMode())) {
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

// visibleLines is visible_lines.
func visibleLines(n *kit.Node) int {
	return max(1, (n.H-taIns(n, 0)-taIns(n, 2))/taLineH(n))
}

// taView is ta_view.
func textareaView(n *kit.Node, axis int) (first, visible, total int) {
	if axis == 0 {
		t := taSync(kit.RendererOf(n), n)

		return t.scroll, visibleLines(n), t.nlines
	}

	return 0, 1, 1
}

// SetView sets the first visible line on axis zero without clamping.
func (w *Textarea) SetView(axis, first int) {
	n := w.BaseWidget()
	if axis == 0 {
		taSync(kit.RendererOf(n), n).scroll = first
	}
}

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
	line := kit.ClampI((y-n.Y-taIns(n, 0))/taLineH(n)+t.scroll, 0, t.nlines-1)

	return taColAt(rd, t, line, float32(x-n.X-taIns(n, 3)))
}

// TextareaIndexAt is BK_textarea_index_at: window coordinates to a byte offset.
func TextareaIndexAt(n *kit.Node, x, y int) int {
	return taOffsetAt(kit.RendererOf(n), n, x, y)
}

// taCaretX is caret_x.
func taCaretX(rd *kit.Renderer, t *textareaData, off int) float32 {
	line := taLineOf(t, off)

	return rd.TextWidth(t.text[t.lines[line]:kit.ClampI(off, t.lines[line], t.len)], false)
}

// Measure returns a width of twelve UI units and the padded row height in pixels.
func (w *Textarea) Measure(rd *kit.Renderer) (int, int) {
	n := w.BaseWidget()

	return 12 * rd.Unit(), n.Rows*taLineH(n) + taPadY(n)
}
