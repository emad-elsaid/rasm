// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// textInteraction coordinates the focused editor, its overlays and platform services.
type textInteraction struct {
	clipboard string
	selection selectionOverlay
	menu      *Base
	ime       imeCtxState
}

func (t *textInteraction) forget(subtree *Base) {
	if t.menu == subtree {
		t.menu = nil
	}

	if n := t.selection.owner; n != nil && n.IsWithin(subtree) {
		t.selection = selectionOverlay{}
	}
}

func (t *textInteraction) finish(ctx *Context, confirm bool) {
	if confirm {
		t.commit(ctx)
	}

	f := ctx.Focus

	ctx.Focus = nil

	if f == nil {
		return
	}

	if editor, ok := f.Widget.(Editor); ok {
		editor.FinishEdit(confirm)
	}

	clearEdit(f)
	Invalidate(f)
}

func (t *textInteraction) key(ctx *Context, text, key string, mods int) (int, bool) {
	if t.menu != nil {
		if mods&Ctrl == 0 && !KeysymIs(key, "Delete") {
			return ctx.popupKey(&InputEvent{Text: text, Keysym: key, Mods: mods}), true
		}

		ctx.ClosePopupsAfter(ctx.Popup(ctx.PopupIndex(t.menu) - 1))
	}

	if ctx.ImeComposing() && (text != "" || KeysymIs(key, "Escape")) {
		return 1, true
	}

	return 0, false
}

// ClipboardGet reads the host clipboard, falling back to this context's last copy.
func (ctx *Context) ClipboardGet() string {
	if ctx == nil {
		return ""
	}

	if s, ok := ctx.Host.ClipGet(); ok {
		return s
	}

	return ctx.text.clipboard
}

// ClipboardSet saves a local copy and updates the host clipboard when available.
func (ctx *Context) ClipboardSet(s string) {
	if ctx == nil {
		return
	}

	ctx.text.clipboard = s
	ctx.Host.ClipSet(s)
}
