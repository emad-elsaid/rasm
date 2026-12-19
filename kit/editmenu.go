// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"runtime"
	"strings"
)

type editAction string

const (
	editUndo      editAction = "Undo"
	editRedo      editAction = "Redo"
	editCut       editAction = "Cut"
	editCopy      editAction = "Copy"
	editPaste     editAction = "Paste"
	editDelete    editAction = "Delete"
	editSelectAll editAction = "Select All"
)

func (a editAction) key() string {
	switch a {
	case editUndo:
		return "z"
	case editRedo:
		return "y"
	case editCut:
		return "x"
	case editCopy:
		return "c"
	case editPaste:
		return "v"
	case editSelectAll:
		return "a"
	default:
		return "Delete"
	}
}

func (a editAction) shortcut() string {
	if a == editDelete {
		return "Del"
	}
	if runtime.GOOS == "darwin" {
		if a == editRedo {
			return "Cmd Shift Z"
		}

		return "Cmd " + strings.ToUpper(a.key())
	}

	return "Ctrl " + strings.ToUpper(a.key())
}

func (ctx *Context) runEditAction(n *Base, a editAction) {
	if n != ctx.Focus || !textMenuTarget(n) {
		return
	}
	if a == editPaste {
		if text := ctx.ClipboardGet(); text != "" && n == ctx.Focus {
			ctx.Key(text, "Paste", 0)
		}

		return
	}
	mods := Ctrl
	if a == editDelete {
		mods = 0
	}
	ctx.Key("", a.key(), mods)
}

func textMenuTarget(n *Base) bool {
	if n == nil || !n.Enabled() || !n.Has(CapTextInput|CapMultilineInput) {
		return false
	}

	return !n.Has(CapNoIme) || activeEdit(n) != nil
}

func (ctx *Context) editMenuKey(text, key string, mods int) (int, bool) {
	if ctx.editMenu == nil {
		return 0, false
	}
	if mods&Ctrl != 0 || KeysymIs(key, "Delete") {
		ctx.ClosePopupsAfter(ctx.Popup(ctx.PopupIndex(ctx.editMenu) - 1))

		return 0, false
	}

	return ctx.popupKey(&InputEvent{Text: text, Keysym: key, Mods: mods}), true
}

// TextContextItems opens an edit at the pointer if needed and builds commands for its selection.
func (ctx *Context) TextContextItems(w Widget, x, y int) []MenuItem {
	n := BaseOf(w)
	if !textMenuTarget(n) || n.Ctx() != ctx {
		return nil
	}
	if ctx.Focus != n {
		if p, ok := n.Widget.(Presser); ok {
			e := ctx.makeEvent(n, x, y, Button3)
			e.Button = 3
			p.Press(&e)
		}
	}
	if ctx.Focus != n {
		return nil
	}
	ctx.ImeCommit()
	undo, redo := ctx.UndoDepth()
	selected := false
	if te := activeEdit(n); te != nil {
		_, _, selected = te.selection()
		undo, redo = te.Undo.pos-1, len(te.Undo.states)-te.Undo.pos
	} else if editor, ok := n.Widget.(interface{ HasSelection() bool }); ok {
		selected = editor.HasSelection()
	}
	item := func(a editAction, enabled bool) MenuItem {
		return MenuItem{
			Text: string(a), Shortcut: a.shortcut(), Checked: -1, Enabled: Btoi(enabled),
			Fn: func(any) { ctx.runEditAction(n, a) },
		}
	}

	return []MenuItem{
		item(editUndo, undo > 0), item(editRedo, redo > 0),
		{Text: "-"},
		item(editCut, selected), item(editCopy, selected), item(editPaste, true), item(editDelete, selected),
		{Text: "-"},
		item(editSelectAll, true),
	}
}
