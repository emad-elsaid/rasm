// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"github.com/emad-elsaid/bui-go/core"
	"github.com/emad-elsaid/bui-go/kit"
)

// Press focuses the field and positions the caret or starts scrolling.
func (w *Textarea) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()
	rd := kit.RendererOf(n)
	ctx := n.Ctx()
	if ctx != nil && ctx.Focus != n {
		ctx.ImeCommit() // the composition stays in the field being left
		if ctx.Focus != nil {
			if editor, ok := ctx.Focus.Widget.(kit.Editor); ok {
				editor.FinishEdit(true)
			}
		}
		ctx.Focus = n
	}
	t := taSync(rd, n)
	t.barDrag = false
	if taBarShown(n, t) { // on the scroller: scroll to the mouse
		track, _ := taBarRects(n, t)
		if e.X >= track.Xmin-taBarPad(n) {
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

// Dbl selects the word at the pointer.
func (w *Textarea) Dbl(e *kit.InputEvent) int {
	n := w.BaseWidget()
	rd := kit.RendererOf(n)
	t := taSync(rd, n)
	a, b := core.StrCursorStepBoundsUTF8(t.text, taOffsetAt(rd, n, e.X, e.Y))
	t.anchor = a
	t.caret = b
	kit.Invalidate(n)

	return 1
}

// Drag moves the scrollbar or extends the selection to the pointer.
func (w *Textarea) Drag(e *kit.InputEvent) int {
	n := w.BaseWidget()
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

// Wheel scrolls three lines per step and returns zero if the view stays put.
func (w *Textarea) Wheel(e *kit.InputEvent) int {
	n := w.BaseWidget()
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

func taNavigate(rd *kit.Renderer, n *kit.Node, t *textareaData, e *kit.InputEvent) (handled, keepX bool) {
	ks := e.Keysym
	ctrl, shift := kit.EvCtrl(e), kit.EvShift(e)

	switch {
	case kit.KeysymIs(ks, "Left"), kit.KeysymIs(ks, "Right"):
		right := kit.KeysymIs(ks, "Right")
		if a, b, sel := TextareaSelection(n); sel && !shift {
			if right {
				a = b
			}
			taMove(t, a, false)
		} else {
			taMove(t, taStep(t, t.caret, right, ctrl), shift)
		}
	case kit.KeysymIs(ks, "Home"):
		start := 0
		if !ctrl {
			start = t.lines[taLineOf(t, t.caret)]
		}
		taMove(t, start, shift)
	case kit.KeysymIs(ks, "End"):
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
		delta := 0

		switch {
		case kit.KeysymIs(ks, "Up"):
			delta = -1
		case kit.KeysymIs(ks, "Down"):
			delta = 1
		case kit.KeysymIs(ks, "Prior"):
			delta = -visibleLines(n)
		case kit.KeysymIs(ks, "Next"):
			delta = visibleLines(n)
		default:
			return false, false
		}

		target := kit.ClampI(taLineOf(t, t.caret)+delta, 0, t.nlines-1)
		taMove(t, taColAt(rd, t, target, t.wantX), shift)

		return true, true
	}

	return true, false
}

func taDeleteKey(rd *kit.Renderer, n *kit.Node, t *textareaData, e *kit.InputEvent) bool {
	if taDeleteSelection(rd, n) {
		return true
	}
	forward := kit.KeysymIs(e.Keysym, "Delete")
	if (forward && t.caret >= t.len) || (!forward && t.caret <= 0) {
		return false
	}

	kit.RecordUndo(n, kit.UndoText)
	next := taStep(t, t.caret, forward, kit.EvCtrl(e))
	start, end := min(t.caret, next), max(t.caret, next)
	taDeleteRaw(t, start, end)
	t.caret = start

	return true
}

func taKeyText(e *kit.InputEvent) string {
	switch {
	case kit.KeysymIs(e.Keysym, "Tab"):
		return "    "
	case kit.KeysymIs(e.Keysym, "Return"), kit.KeysymIs(e.Keysym, "KP_Enter"):
		return "\n"
	case e.Text != "" && e.Text[0] >= 0x20 && !kit.EvCtrl(e):
		return e.Text
	}

	return ""
}

func taReplaceSelection(rd *kit.Renderer, n *kit.Node, t *textareaData, text string) {
	kit.RecordUndo(n, kit.UndoText)
	taDeleteSelection(rd, n)
	taInsertRaw(t, t.caret, text)
	t.caret += len(text)
}

func taAfterKey(rd *kit.Renderer, n *kit.Node, t *textareaData, keepX, edited bool) {
	if !keepX {
		taReindex(rd, n)
		t.wantX = taCaretX(rd, t, t.caret)
	}
	if edited {
		taChanged(rd, n)
	}
	TextareaSee(n, t.caret)
}

// Key handles navigation, clipboard commands and edits while focused.
func (w *Textarea) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()
	ctx := n.Ctx()
	if ctx == nil || ctx.Focus != n || !n.Enabled() {
		return 0
	}
	rd := kit.RendererOf(n)
	t := taSync(rd, n)
	ks := e.Keysym
	ctrl := kit.EvCtrl(e)
	edited, keepX := false, false

	switch {
	case kit.KeysymIs(ks, "Escape"):
		ctx.Focus = nil
		t.anchor = -1
		kit.Invalidate(n)

		return 1
	case ctrl && kit.KeysymIs(ks, "a"):
		t.anchor = 0
		t.caret = t.len
	case ctrl && (kit.KeysymIs(ks, "c") || kit.KeysymIs(ks, "x")):
		if a, b, sel := TextareaSelection(n); sel {
			ctx.ClipboardSet(t.text[a:b])
			if kit.KeysymIs(ks, "x") {
				edited = taDeleteSelection(rd, n)
			}
		}
	case ctrl && kit.KeysymIs(ks, "v"):
		// Even an empty paste records undo and clears the selection.
		taReplaceSelection(rd, n, t, ctx.ClipboardGet())
		edited = true

	case kit.KeysymIs(ks, "BackSpace"), kit.KeysymIs(ks, "Delete"):
		edited = taDeleteKey(rd, n, t, e)
	default:
		if moved, vertical := taNavigate(rd, n, t, e); moved {
			keepX = vertical
			break
		}
		ins := taKeyText(e)
		if ins == "" {
			return 0
		}
		taReplaceSelection(rd, n, t, ins)
		t.anchor = -1
		edited = true
	}

	taAfterKey(rd, n, t, keepX, edited)

	return 1
}

// CursorAt requests the text cursor throughout the field.
func (w *Textarea) CursorAt(x, y int) int {
	return kit.CursorText
}

// FinishEdit clears the selection without reverting edits.
func (w *Textarea) FinishEdit(confirm bool) {
	n := w.BaseWidget()
	taSync(kit.RendererOf(n), n).anchor = -1
	kit.Invalidate(n)
}
