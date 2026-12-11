// SPDX-License-Identifier: GPL-3.0-or-later
package textarea

import (
	"github.com/emad-elsaid/bui-go/core"
	"github.com/emad-elsaid/bui-go/kit"
)

// taPress is ta_press.
func (textareaBehaviour) Press(n *kit.Node, e *kit.InputEvent) int {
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
func (textareaBehaviour) Dbl(n *kit.Node, e *kit.InputEvent) int {
	rd := kit.RendererOf(n)
	t := taSync(rd, n)
	a, b := core.StrCursorStepBoundsUTF8(t.text, taOffsetAt(rd, n, e.X, e.Y))
	t.anchor = a
	t.caret = b
	kit.Invalidate(n)
	return 1
}

// taDrag is ta_drag.
func (textareaBehaviour) Drag(n *kit.Node, e *kit.InputEvent) int {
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
func (textareaBehaviour) Wheel(n *kit.Node, e *kit.InputEvent) int {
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
func (textareaBehaviour) Key(n *kit.Node, e *kit.InputEvent) int {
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
func (textareaBehaviour) CursorAt(n *kit.Node, x, y int) int { return kit.CursorText }

// taFinish is ta_finish.
func (textareaBehaviour) FinishEdit(n *kit.Node, confirm bool) {
	taSync(kit.RendererOf(n), n).anchor = -1
	kit.Invalidate(n)
}
