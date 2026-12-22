// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
)

// Press focuses the field and positions the caret or starts scrolling.
func (w *Textarea) Press(e *rasm.InputEvent) int {
	rd := rasm.RendererOf(w)
	ctx := w.Ctx()

	if ctx != nil && ctx.Focus != &w.Base {
		ctx.ImeCommit() // the composition stays in the field being left

		if ctx.Focus != nil {
			if editor, ok := ctx.Focus.Widget.(rasm.Editor); ok {
				editor.FinishEdit(true)
			}
		}

		ctx.Focus = &w.Base
	}

	t := taSync(rd, w)

	t.barDrag = false

	if taBarShown(w) { // on the scroller: scroll to the mouse
		track, _ := taBarRects(w)
		if e.X >= track.Xmin-taBarPad(w) {
			t.barDrag = true

			taBarTo(w, e.Y)

			return 1
		}
	}

	taMove(t, taOffsetAt(rd, w, e.X, e.Y), rasm.EvShift(e))

	t.wantX = taCaretX(rd, t, t.caret)

	w.Invalidate()

	return 1
}

// Dbl selects the word at the pointer.
func (w *Textarea) Dbl(e *rasm.InputEvent) int {
	rd := rasm.RendererOf(w)
	t := taSync(rd, w)
	a, b := core.StrCursorStepBoundsUTF8(t.text, taOffsetAt(rd, w, e.X, e.Y))

	t.anchor = a
	t.caret = b

	w.Invalidate()

	return 1
}

// SelectingText excludes drags on the scrollbar.
func (w *Textarea) SelectingText() bool {
	return !w.barDrag
}

// ReverseSelection makes the fixed endpoint the moving caret.
func (w *Textarea) ReverseSelection() {
	if w.anchor >= 0 {
		w.anchor, w.caret = w.caret, w.anchor
	}
}

// CollapseSelection drops the anchor without moving the caret.
func (w *Textarea) CollapseSelection() {
	w.anchor = -1
}

// Drag moves the scrollbar or extends the selection to the pointer.
func (w *Textarea) Drag(e *rasm.InputEvent) int {
	rd := rasm.RendererOf(w)
	t := taSync(rd, w)

	if t.barDrag {
		taBarTo(w, e.Y)

		return 1
	}

	if t.anchor < 0 {
		t.anchor = t.caret
	}

	t.caret = taOffsetAt(rd, w, e.X, e.Y)
	w.see(t.caret)

	return 1
}

// Wheel scrolls three lines per step and returns zero if the view stays put.
func (w *Textarea) Wheel(e *rasm.InputEvent) int {
	if rasm.EvShift(e) {
		return 0
	}

	t := taSync(rasm.RendererOf(w), w)
	ns := rasm.ClampI(t.scroll-3*e.Delta, 0, max(0, t.nlines-visibleLines(w)))

	if ns != t.scroll {
		t.scroll = ns

		w.Invalidate()

		return 1
	}

	return 0
}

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

func taNavigate(rd *rasm.Renderer, n *Textarea, e *rasm.InputEvent) (handled, keepX bool) {
	t := &n.textareaData
	ks := e.Keysym
	ctrl, shift := rasm.EvCtrl(e), rasm.EvShift(e)

	switch {
	case rasm.KeysymIs(ks, "Left"), rasm.KeysymIs(ks, "Right"):
		right := rasm.KeysymIs(ks, "Right")
		if a, b, sel := n.selection(); sel && !shift {
			if right {
				a = b
			}

			taMove(t, a, false)
		} else {
			taMove(t, taStep(t, t.caret, right, ctrl), shift)
		}
	case rasm.KeysymIs(ks, "Home"):
		start := 0
		if !ctrl {
			start = t.lines[taLineOf(t, t.caret)]
		}

		taMove(t, start, shift)
	case rasm.KeysymIs(ks, "End"):
		end := t.len
		if !ctrl {
			line := taLineOf(t, t.caret)

			end = taLineEnd(t, line)
			// Keep the caret before a soft wrap.
			if line+1 < t.nlines && t.soft[line+1] && end > t.lines[line] {
				end--
			}
		}

		taMove(t, end, shift)
	default:
		var delta int

		switch {
		case rasm.KeysymIs(ks, "Up"):
			delta = -1
		case rasm.KeysymIs(ks, "Down"):
			delta = 1
		case rasm.KeysymIs(ks, "Prior"):
			delta = -visibleLines(n)
		case rasm.KeysymIs(ks, "Next"):
			delta = visibleLines(n)
		default:
			return false, false
		}

		target := rasm.ClampI(taLineOf(t, t.caret)+delta, 0, t.nlines-1)
		taMove(t, taColAt(rd, t, target, t.wantX), shift)

		return true, true
	}

	return true, false
}

func taDeleteKey(rd *rasm.Renderer, n *Textarea, e *rasm.InputEvent) bool {
	t := &n.textareaData
	if taDeleteSelection(rd, n) {
		return true
	}

	forward := rasm.KeysymIs(e.Keysym, "Delete")
	if (forward && t.caret >= t.len) || (!forward && t.caret <= 0) {
		return false
	}

	rasm.RecordUndo(n, rasm.UndoText)

	next := taStep(t, t.caret, forward, rasm.EvCtrl(e))
	start, end := min(t.caret, next), max(t.caret, next)
	taDeleteRaw(t, start, end)

	t.caret = start

	return true
}

func taKeyText(e *rasm.InputEvent) string {
	switch {
	case rasm.KeysymIs(e.Keysym, "Paste"):
		return e.Text
	case rasm.KeysymIs(e.Keysym, "Tab"):
		return "    "
	case rasm.KeysymIs(e.Keysym, "Return"), rasm.KeysymIs(e.Keysym, "KP_Enter"):
		return "\n"
	case e.Text != "" && e.Text[0] >= 0x20 && !rasm.EvCtrl(e):
		return e.Text
	}

	return ""
}

func taReplaceSelection(rd *rasm.Renderer, n *Textarea, text string) {
	t := &n.textareaData
	rasm.RecordUndo(n, rasm.UndoText)
	taDeleteSelection(rd, n)
	taInsertRaw(t, t.caret, text)

	t.caret += len(text)
}

func taAfterKey(rd *rasm.Renderer, n *Textarea, keepX, edited bool) {
	t := &n.textareaData
	if !keepX {
		taReindex(rd, n)

		t.wantX = taCaretX(rd, t, t.caret)
	}

	if edited {
		taChanged(rd, n)
	}

	n.see(t.caret)
}

func (w *Textarea) actionKey(ctx *rasm.Context, e *rasm.InputEvent) bool {
	mods := e.Mods & (rasm.Shift | rasm.Ctrl | rasm.Alt)
	if w.onSubmit != nil && mods == w.submitMods &&
		(rasm.KeysymIs(e.Keysym, "Return") || rasm.KeysymIs(e.Keysym, "KP_Enter")) {
		if !ctx.ImeComposing() {
			w.onSubmit(w.TextValue())
		}

		return true
	}

	return false
}

func (w *Textarea) paste(ctx *rasm.Context) {
	var text string

	if w.onPasteImage != nil && ctx.HasImageClipboard() {
		if img, ok := ctx.ClipboardImage(); ok {
			w.onPasteImage(img)

			return
		}

		var ok bool

		text, ok = ctx.Host.ClipGet()

		if !ok {
			return
		}
	} else {
		text = ctx.ClipboardGet()
	}

	rd := rasm.RendererOf(w)
	taReplaceSelection(rd, w, text)
	taAfterKey(rd, w, false, true)
}

// Key handles navigation, clipboard commands and edits while focused.
func (w *Textarea) Key(e *rasm.InputEvent) int {
	ctx := w.Ctx()
	if ctx == nil || ctx.Focus != &w.Base || !w.Enabled() {
		return 0
	}

	if w.actionKey(ctx, e) {
		return 1
	}

	rd := rasm.RendererOf(w)
	t := taSync(rd, w)
	ks, ctrl := e.Keysym, rasm.EvCtrl(e)
	edited, keepX := false, false

	switch {
	case rasm.KeysymIs(ks, "Escape"):
		ctx.Focus = nil
		t.anchor = -1

		w.Invalidate()

		return 1
	case ctrl && rasm.KeysymIs(ks, "a"):
		t.anchor = 0
		t.caret = t.len
	case ctrl && (rasm.KeysymIs(ks, "c") || rasm.KeysymIs(ks, "x")):
		if a, b, sel := w.selection(); sel {
			ctx.ClipboardSet(t.text[a:b])

			if rasm.KeysymIs(ks, "x") {
				edited = taDeleteSelection(rd, w)
			}
		}
	case ctrl && rasm.KeysymIs(ks, "v"):
		w.paste(ctx)

		return 1
	case rasm.KeysymIs(ks, "BackSpace"), rasm.KeysymIs(ks, "Delete"):
		edited = taDeleteKey(rd, w, e)
	default:
		if moved, vertical := taNavigate(rd, w, e); moved {
			keepX = vertical

			break
		}

		ins := taKeyText(e)
		if ins == "" {
			return 0
		}

		taReplaceSelection(rd, w, ins)

		t.anchor = -1
		edited = true
	}

	taAfterKey(rd, w, keepX, edited)

	return 1
}

// CursorAt requests the text cursor throughout the field.
func (w *Textarea) CursorAt(x, y int) int {
	return rasm.CursorText
}

// FinishEdit clears the selection without reverting edits.
func (w *Textarea) FinishEdit(confirm bool) {
	taSync(rasm.RendererOf(w), w).anchor = -1
	w.Invalidate()
}
