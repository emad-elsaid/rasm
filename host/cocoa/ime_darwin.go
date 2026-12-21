//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"math"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm"
)

func (w *Window) editor() *rasm.TextEdit {
	if !w.ctx.ImeTextFocus() {
		return nil
	}

	if e, ok := w.ctx.Focus.Widget.(interface{ ActiveEdit() *rasm.TextEdit }); ok {
		return e.ActiveEdit()
	}

	return nil
}

func textMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: objc.RegisterName("insertText:replacementRange:"), Fn: insertText},
		{Cmd: objc.RegisterName("setMarkedText:selectedRange:replacementRange:"), Fn: setMarked},
		{Cmd: objc.RegisterName("unmarkText"), Fn: unmark},
		{Cmd: objc.RegisterName("hasMarkedText"), Fn: hasMarked},
		{Cmd: objc.RegisterName("markedRange"), Fn: markedRange},
		{Cmd: objc.RegisterName("selectedRange"), Fn: selectedRange},
		{Cmd: objc.RegisterName("firstRectForCharacterRange:actualRange:"), Fn: caretRect},
		{Cmd: objc.RegisterName("doCommandBySelector:"), Fn: command},
		{Cmd: objc.RegisterName("validAttributesForMarkedText"), Fn: validAttributes},
		{Cmd: objc.RegisterName("attributedSubstringForProposedRange:actualRange:"), Fn: substring},
		{Cmd: objc.RegisterName("characterIndexForPoint:"), Fn: characterIndex},
	}
}

func plainString(s objc.ID) objc.ID {
	if get[bool](s, "isKindOfClass:", class("NSAttributedString")) {
		return send(s, "string")
	}

	return s
}

func insertText(view objc.ID, _ objc.SEL, s objc.ID, replacement textRange) {
	if w := app.windows[view]; w != nil {
		if !w.ctx.ImeComposing() || replacement != w.marked {
			selectReplacement(w.editor(), replacement)
		}

		w.ctx.ImeEvent(rasm.ImeComposition, &rasm.ImeEvent{Result: text(plainString(s))})
		w.ctx.ImeEvent(rasm.ImeCompositionEnd, nil)

		w.marked, w.selected = textRange{}, textRange{}
	}
}

func setMarked(view objc.ID, _ objc.SEL, value objc.ID, sel, replacement textRange) {
	w := app.windows[view]
	if w == nil {
		return
	}

	s := plainString(value)
	composite := text(s)

	if composite == "" {
		w.ctx.ImeEvent(rasm.ImeCompositionEnd, nil)

		w.marked, w.selected = textRange{}, textRange{}

		return
	}

	if !w.ctx.ImeComposing() {
		edit := w.editor()
		selectReplacement(edit, replacement)

		w.marked.Location = editSelection(edit).Location
		w.ctx.ImeEvent(rasm.ImeCompositionStart, nil)
	}

	w.marked.Length = get[int](s, "length")
	w.selected = textRange{w.marked.Location + sel.Location, sel.Length}

	start := byteOffset(composite, sel.Location)
	end := byteOffset(composite, sel.Location+sel.Length)
	w.ctx.ImeEvent(
		rasm.ImeComposition,
		&rasm.ImeEvent{Composite: composite, CursorPos: start, SelStart: start, SelEnd: end},
	)
}

func unmark(view objc.ID, _ objc.SEL) {
	if w := app.windows[view]; w != nil {
		w.ctx.ImeCommit()

		w.marked, w.selected = textRange{}, textRange{}
	}
}

func hasMarked(view objc.ID, _ objc.SEL) bool {
	w := app.windows[view]

	return w != nil && w.ctx.ImeComposing()
}

func markedRange(view objc.ID, sel objc.SEL) textRange {
	if hasMarked(view, sel) {
		return app.windows[view].marked
	}

	return textRange{Location: math.MaxInt}
}

func selectedRange(view objc.ID, sel objc.SEL) textRange {
	if hasMarked(view, sel) {
		return app.windows[view].selected
	}

	if w := app.windows[view]; w != nil {
		return editSelection(w.editor())
	}

	return textRange{}
}

func caretRect(view objc.ID, _ objc.SEL, requested textRange, actual *textRange) rect {
	w := app.windows[view]
	if w == nil {
		return rect{}
	}

	if actual != nil {
		*actual = requested
	}

	s, _ := w.ctx.ImeState()
	r := rect{
		X: float64(s.CaretX) / w.scale, Y: float64(w.height-s.CaretY-s.CaretH) / w.scale,
		W: float64(s.CaretW) / w.scale, H: float64(s.CaretH) / w.scale,
	}

	return get[rect](w.id, "convertRectToScreen:", r)
}

func command(view objc.ID, _ objc.SEL, _ objc.SEL) {
	if w := app.windows[view]; w != nil {
		w.command = true
	}
}

func validAttributes(objc.ID, objc.SEL) objc.ID {
	return send(class("NSArray"), "array")
}

func substring(objc.ID, objc.SEL, textRange, *textRange) objc.ID {
	return 0
}

func characterIndex(objc.ID, objc.SEL, point) int {
	return math.MaxInt
}
