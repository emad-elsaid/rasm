// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"github.com/emad-elsaid/rasm"
)

func taTextF(rd *rasm.Renderer, x, baseline float32, s string, c [4]float32) {
	if s == "" || c[3] <= 0 {
		return
	}

	rd.R.SetFont(rd.FontFamily(), int(rasm.TextMode()))

	px := rasm.FloorF(x + 0.5)
	py := rasm.FloorF(baseline + 0.5)
	shadow := 0

	if rd.TextShadow() {
		shadow = rd.Shadow
	}

	switch shadow {
	case 1:
		sc := [4]float32{0, 0, 0, 0.5 * c[3]}
		rd.R.DrawText(px, py+1, s, rd.FontSize(), sc)
	case 3:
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

// Draw backgrounds before text, splitting at span boundaries so later spans win.
func taDrawLineSpans(rd *rasm.Renderer, t *textareaData, a, b int, x float32, line *rasm.Rect, def [4]uint8) {
	a = rasm.ClampI(a, 0, t.len)

	b = rasm.ClampI(b, 0, t.len)
	for i := range t.spans { // backgrounds first
		s := &t.spans[i]
		s0 := rasm.ClampI(max(s.Start, a), 0, t.len)
		s1 := rasm.ClampI(min(s.End, b), 0, t.len)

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

// taDrawCaretLine underlines the active IME composition.
func taDrawCaretLine(rd *rasm.Renderer, n *Textarea, a, b int, x float32, line *rasm.Rect, def [4]uint8) {
	t := &n.textareaData
	c := &t.ime
	caret := rasm.ClampI(t.caret, a, t.len)
	cx := x + rd.TextWidth(t.text[a:caret], false)
	taDrawLineSpans(rd, t, a, caret, x, line, def)
	rd.TextOut(cx, rd.TextBaseline(*line), c.Text, def, false)
	taDrawLineSpans(rd, t, caret, b, cx+rd.TextWidth(c.Text, false), line, def)
	rd.ImeDrawUnderline(c, cx, float32(line.Ymax), float32(line.W()), def, false)
}

func taDrawState(n *Textarea, focused bool) int {
	st := 0
	if !n.Enabled() {
		st = rasm.STDisabled
	} else if n.Hovered() {
		st = rasm.STHover
	}

	if focused {
		st = rasm.STSelect
	}

	return st
}

func (w *Textarea) selectionGeometry(rd *rasm.Renderer, selected bool) {
	t := &w.textareaData

	t.ime.CaretValid = false
	t.ime.SetAnchor(rasm.Rect{})

	if selected {
		lh := taLineH(w)
		y := w.Y + taIns(w, 0) + (taLineOf(t, t.anchor)-t.scroll)*lh
		x := float32(w.X+taIns(w, 3)) + taCaretX(rd, t, t.anchor)
		t.ime.SetAnchor(rasm.R(rasm.IRound(x), y, 1, lh))
	}
}

// CaretRect returns the unclipped caret in window pixels, including scroll and IME offsets.
func (w *Textarea) CaretRect() rasm.Rect {
	rd := rasm.RendererOf(w)
	t := taSync(rd, w)
	lh := taLineH(w)
	y := w.Y + taIns(w, 0) + (taLineOf(t, t.caret)-t.scroll)*lh
	x := float32(w.X+taIns(w, 3)) + taCaretX(rd, t, t.caret) + rd.ImeCaretOffset(&t.ime, false)
	width := max(1, rasm.IRound(0.1*float32(rd.Unit())))

	return rasm.R(int(rasm.FloorF(x)), y, width, lh)
}

// Draw paints visible lines, selection, caret and IME composition.
func (w *Textarea) Draw(rd *rasm.Renderer) {
	t := taSync(rd, w)
	ctx := w.Ctx()
	focused := ctx != nil && ctx.Focus == &w.Base
	r := rasm.NodeRect(w)
	st := taDrawState(w, focused)
	colors := rd.WidgetState(&rd.Theme.Textfield, st)
	rd.WidgetTextbut(&colors, r, st, w.Corners)

	top := w.Y + taIns(w, 0)
	lh := taLineH(w)
	rd.ClipPush(w.X+2, w.Y+2, w.W-4, w.H-4)

	t.scroll = rasm.ClampI(t.scroll, 0, max(0, t.nlines-1))

	a, b, sel := w.selection()

	x0 := float32(w.X + taIns(w, 3))
	w.selectionGeometry(rd, focused && sel)

	caretLine := taLineOf(t, t.caret)

	for line := t.scroll; line < t.nlines; line++ {
		y := top + (line-t.scroll)*lh
		if y > w.Y+w.H {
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

		lr := rasm.R(w.X, y, w.W, lh)
		if focused && len(t.ime.Text) > 0 && line == caretLine {
			taDrawCaretLine(rd, w, la, lb, x0, &lr, colors.Text)
		} else {
			taDrawLineSpans(rd, t, la, lb, x0, &lr, colors.Text)
		}

		if focused && line == caretLine {
			c := w.CaretRect()
			rd.Fill(float32(c.Xmin), float32(y)+1, float32(c.W()),
				float32(lh)-2, rd.Theme.Cursor)
			rasm.ImeSetCandidate(&t.ime, w.X, y+lh+1) // the caret line's lower edge
			rasm.ImeSetCaret(&t.ime, c.Xmin, c.Ymin, c.W(), c.H())
		}
	}

	rd.ClipPop()
}
