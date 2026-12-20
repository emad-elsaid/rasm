// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"github.com/emad-elsaid/bui-go/core"
	"github.com/emad-elsaid/bui-go/kit"
)

// Press focuses the field and positions the caret or starts scrolling.
func (w *Textarea) Press(e *kit.InputEvent) int {
	rd := kit.RendererOf(w)
	ctx := w.Ctx()
	if ctx != nil && ctx.Focus != &w.Base {
		ctx.ImeCommit() // the composition stays in the field being left
		if ctx.Focus != nil {
			if editor, ok := ctx.Focus.Widget.(kit.Editor); ok {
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
	taMove(t, taOffsetAt(rd, w, e.X, e.Y), kit.EvShift(e))
	t.wantX = taCaretX(rd, t, t.caret)
	w.Invalidate()

	return 1
}

// Dbl selects the word at the pointer.
func (w *Textarea) Dbl(e *kit.InputEvent) int {
	rd := kit.RendererOf(w)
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
func (w *Textarea) Drag(e *kit.InputEvent) int {
	rd := kit.RendererOf(w)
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
func (w *Textarea) Wheel(e *kit.InputEvent) int {
	if kit.EvShift(e) {
		return 0
	}
	t := taSync(kit.RendererOf(w), w)
	ns := kit.ClampI(t.scroll-3*e.Delta, 0, max(0, t.nlines-visibleLines(w)))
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

func taNavigate(rd *kit.Renderer, n *Textarea, e *kit.InputEvent) (handled, keepX bool) {
	t := &n.textareaData
	ks := e.Keysym
	ctrl, shift := kit.EvCtrl(e), kit.EvShift(e)

	switch {
	case kit.KeysymIs(ks, "Left"), kit.KeysymIs(ks, "Right"):
		right := kit.KeysymIs(ks, "Right")
		if a, b, sel := n.selection(); sel && !shift {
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

func taDeleteKey(rd *kit.Renderer, n *Textarea, e *kit.InputEvent) bool {
	t := &n.textareaData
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
	case kit.KeysymIs(e.Keysym, "Paste"):
		return e.Text
	case kit.KeysymIs(e.Keysym, "Tab"):
		return "    "
	case kit.KeysymIs(e.Keysym, "Return"), kit.KeysymIs(e.Keysym, "KP_Enter"):
		return "\n"
	case e.Text != "" && e.Text[0] >= 0x20 && !kit.EvCtrl(e):
		return e.Text
	}

	return ""
}

func taReplaceSelection(rd *kit.Renderer, n *Textarea, text string) {
	t := &n.textareaData
	kit.RecordUndo(n, kit.UndoText)
	taDeleteSelection(rd, n)
	taInsertRaw(t, t.caret, text)
	t.caret += len(text)
}

func taAfterKey(rd *kit.Renderer, n *Textarea, keepX, edited bool) {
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

func (w *Textarea) actionKey(ctx *kit.Context, e *kit.InputEvent) bool {
	mods := e.Mods & (kit.Shift | kit.Ctrl | kit.Alt)
	if w.onSubmit != nil && mods == w.submitMods &&
		(kit.KeysymIs(e.Keysym, "Return") || kit.KeysymIs(e.Keysym, "KP_Enter")) {
		if !ctx.ImeComposing() {
			w.onSubmit(w.TextValue())
		}

		return true
	}

	return false
}

func (w *Textarea) paste(ctx *kit.Context) {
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
	rd := kit.RendererOf(w)
	taReplaceSelection(rd, w, text)
	taAfterKey(rd, w, false, true)
}

// Key handles navigation, clipboard commands and edits while focused.
func (w *Textarea) Key(e *kit.InputEvent) int {
	ctx := w.Ctx()
	if ctx == nil || ctx.Focus != &w.Base || !w.Enabled() {
		return 0
	}
	if w.actionKey(ctx, e) {
		return 1
	}
	rd := kit.RendererOf(w)
	t := taSync(rd, w)
	ks, ctrl := e.Keysym, kit.EvCtrl(e)
	edited, keepX := false, false

	switch {
	case kit.KeysymIs(ks, "Escape"):
		ctx.Focus = nil
		t.anchor = -1
		w.Invalidate()

		return 1
	case ctrl && kit.KeysymIs(ks, "a"):
		t.anchor = 0
		t.caret = t.len
	case ctrl && (kit.KeysymIs(ks, "c") || kit.KeysymIs(ks, "x")):
		if a, b, sel := w.selection(); sel {
			ctx.ClipboardSet(t.text[a:b])
			if kit.KeysymIs(ks, "x") {
				edited = taDeleteSelection(rd, w)
			}
		}
	case ctrl && kit.KeysymIs(ks, "v"):
		w.paste(ctx)

		return 1

	case kit.KeysymIs(ks, "BackSpace"), kit.KeysymIs(ks, "Delete"):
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
	return kit.CursorText
}

// FinishEdit clears the selection without reverting edits.
func (w *Textarea) FinishEdit(confirm bool) {
	taSync(kit.RendererOf(w), w).anchor = -1
	w.Invalidate()
}
