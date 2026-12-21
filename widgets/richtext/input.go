// SPDX-License-Identifier: GPL-3.0-or-later

package richtext

import (
	"sort"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
)

// Press starts a selection or extends it from the anchor with Shift.
func (w *Richtext) Press(e *rasm.InputEvent) int {
	blocks, i := w.blocks()
	for _, b := range blocks {
		b.discardBlurred()
	}

	if ctx := w.Ctx(); ctx != nil {
		ctx.Focus = &w.Base
	}

	pos, run := w.hit(e)

	w.pressed = run

	if rasm.EvShift(e) {
		w.pressed = -1
	} else {
		setAnchor(blocks, i, pos)
	}

	extend(blocks, i, pos)

	return 1
}

// Drag extends the selection and cancels link activation.
func (w *Richtext) Drag(e *rasm.InputEvent) int {
	if ctx := w.Ctx(); ctx != nil && ctx.Focus != &w.Base {
		return 0
	}

	w.pressed = -1

	blocks, _ := w.blocks()
	j := nearest(blocks, e.X, e.Y)
	local := *e

	local.Lx, local.Ly = e.X-blocks[j].X, e.Y-blocks[j].Y

	pos, _ := blocks[j].hit(&local)
	extend(blocks, j, pos)

	return 1
}

// Release finishes the drag or activates the same link run that was pressed.
func (w *Richtext) Release(e *rasm.InputEvent) int {
	if e.Dragged {
		return w.Drag(e)
	}

	pressed := w.pressed

	w.pressed = -1

	if pressed >= 0 && e.Inside && w.onLink != nil {
		if _, run := w.hit(e); run == pressed {
			w.onLink(w.runs[run].Link)
		}
	}

	return 1
}

// FinishEdit clears highlights on blur while allowing Shift to transfer focus between blocks.
func (w *Richtext) FinishEdit(bool) {
	blocks, _ := w.blocks()
	ctx := w.Ctx()
	transfer := false

	for _, b := range blocks {
		if b != w && ctx != nil && b.Contains(ctx.PressX, ctx.PressY) {
			transfer = true

			break
		}
	}

	w.clearSelection(transfer)
}

// Key handles select-all, copy and Escape without enabling text editing.
func (w *Richtext) Key(e *rasm.InputEvent) int {
	if ctx := w.Ctx(); ctx == nil || ctx.Focus != &w.Base || !w.Enabled() {
		return 0
	}

	switch {
	case rasm.EvCtrl(e) && rasm.KeysymIs(e.Keysym, "a"):
		blocks, _ := w.blocks()
		last := len(blocks) - 1
		setAnchor(blocks, 0, 0)
		selectRange(blocks, 0, 0, last, len(blocks[last].text))
	case rasm.EvCtrl(e) && rasm.KeysymIs(e.Keysym, "c"):
		if s := w.SelectedText(); s != "" {
			w.Ctx().ClipboardSet(s)
		}
	case rasm.KeysymIs(e.Keysym, "Escape"):
		w.Ctx().EndEdit(true)
	default:
		return 0
	}

	return 1
}

func (w *Richtext) hit(e *rasm.InputEvent) (int, int) {
	rd := rasm.RendererOf(w)
	p := &w.page

	if p.limit != w.W || len(p.lines) == 0 {
		p = w.wrap(rd, w.W)
	}

	if e.Ly < 0 {
		return 0, -1
	}

	i := p.lineAt(e.Ly)
	if i == len(p.lines) {
		return len(w.text), -1
	}

	row := p.lines[i]
	if e.Lx < 0 {
		return row.start, -1
	}

	for _, f := range row.parts {
		x := float32(e.Lx) - f.x
		if x >= f.width {
			continue
		}

		pos := f.fit(rd, w.text, x)
		if pos < f.end {
			next, _ := core.StrCursorStepNextUTF8(w.text[:f.end], pos)
			if 2*x >= f.measure(rd, w.text, pos)+f.measure(rd, w.text, next) {
				pos = next
			}
		}

		if w.runs[f.run].Link != "" {
			return pos, f.run
		}

		return pos, -1
	}

	return row.end, -1
}

func (p *layout) lineAt(y int) int {
	return sort.Search(len(p.lines), func(i int) bool {
		row := p.lines[i]

		return row.top+row.height > y
	})
}
