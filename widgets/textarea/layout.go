// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
)

// Use a line pitch of 1.2 em for Inter.
func taLineH(n *Textarea) int {
	return max(1, rasm.IRound(1.2*rasm.RendererOf(n).FontSize()))
}

func taPadX(n *Textarea) int {
	return rasm.RendererOf(n).Pad()
}

// Center the first line in one widget unit.
func taPadY(n *Textarea) int {
	return max(0, rasm.RendererOf(n).Unit()-taLineH(n))
}

// taIns returns the text inset for the top, right, bottom or left side, numbered from zero.
func taIns(n *Textarea, side int) int {
	t := &n.textareaData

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
		base += rasm.IRound(hpx(rasm.RendererOf(n), t.pad[side]))
	}

	return base
}

// hpx converts CSS pixels to device pixels.
func hpx(rd *rasm.Renderer, css float32) float32 {
	return css * rd.Scale()
}

func taWrapEnd(rd *rasm.Renderer, t *textareaData, start, b, wrapPx int) int {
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
func taSplit(rd *rasm.Renderer, t *textareaData, wrapPx int, store bool) int {
	var (
		lines []int
		soft  []bool
	)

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

func taWraps(n *Textarea) bool {
	return n.grow || (n.HTML && !n.nowrap)
}

// taWrapPx returns the available text width or zero when wrapping is disabled.
func taWrapPx(n *Textarea, w int) int {
	if taWraps(n) && w > 0 {
		return max(1, w-taIns(n, 1)-taIns(n, 3))
	}

	return 0
}

func taBarW(n *Textarea) int {
	return max(2, rasm.IRound(hpx(rasm.RendererOf(n), 5)))
}

func taBarPad(n *Textarea) int {
	return max(1, rasm.IRound(hpx(rasm.RendererOf(n), 2)))
}

func taReindex(rd *rasm.Renderer, n *Textarea) {
	t := &n.textareaData
	wrap := taWrapPx(n, n.W)

	t.wrappedPx = wrap
	t.wrappedH = n.H
	t.wrappedMode = rasm.TextMode()
	t.nlines = taSplit(rd, t, wrap, true)

	if wrap > 0 && n.H > 0 && t.nlines > visibleLines(n) {
		// the scroller takes its width from the text
		t.nlines = taSplit(rd, t, max(1, wrap-taBarW(n)-taBarPad(n)), true)
	}
}

// taSync wraps the buffer for the current width.
func taSync(rd *rasm.Renderer, n *Textarea) *textareaData {
	t := &n.textareaData
	wrap := taWrapPx(n, n.W)

	if wrap != t.wrappedPx || (wrap > 0 && (t.wrappedH != n.H || t.wrappedMode != rasm.TextMode())) {
		taReindex(rd, n)
	}

	return t
}

func taLineEnd(t *textareaData, line int) int {
	if line+1 < t.nlines {
		if t.soft[line+1] {
			return t.lines[line+1]
		}

		return t.lines[line+1] - 1
	}

	return t.len
}

// taLineHardEnd reports whether a newline rather than wrapping ends the line.
func taLineHardEnd(t *textareaData, line int) bool {
	return line+1 < t.nlines && !t.soft[line+1]
}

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

func visibleLines(n *Textarea) int {
	return max(1, (n.H-taIns(n, 0)-taIns(n, 2))/taLineH(n))
}

// View returns the first line, visible line count and total lines on axis zero.
func (w *Textarea) View(axis int) (first, visible, total int) {
	if axis == 0 {
		t := taSync(rasm.RendererOf(w), w)

		return t.scroll, visibleLines(w), t.nlines
	}

	return 0, 1, 1
}

// SetView sets the first visible line on axis zero without clamping.
func (w *Textarea) SetView(axis, first int) {
	if axis == 0 {
		taSync(rasm.RendererOf(w), w).scroll = first
	}
}

// taColAt returns the byte offset closest to a pixel on the line.
func taColAt(rd *rasm.Renderer, t *textareaData, line int, px float32) int {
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

func taOffsetAt(rd *rasm.Renderer, n *Textarea, x, y int) int {
	t := taSync(rd, n)
	line := rasm.ClampI((y-n.Y-taIns(n, 0))/taLineH(n)+t.scroll, 0, t.nlines-1)

	return taColAt(rd, t, line, float32(x-n.X-taIns(n, 3)))
}

// IndexAt maps window coordinates to a byte offset.
func IndexAt(n *Textarea, x, y int) int {
	return taOffsetAt(rasm.RendererOf(n), n, x, y)
}

func taCaretX(rd *rasm.Renderer, t *textareaData, off int) float32 {
	line := taLineOf(t, off)

	return rd.TextWidth(t.text[t.lines[line]:rasm.ClampI(off, t.lines[line], t.len)], false)
}

// Measure returns a width of twelve UI units and the padded row height in pixels.
func (w *Textarea) Measure(rd *rasm.Renderer) (int, int) {
	return 12 * rd.Unit(), w.Rows*taLineH(w) + taPadY(w)
}
