// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "sync"

// textInteraction coordinates the focused editor, its overlays and platform services.
type textInteraction struct {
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

// shared: contexts without a system clipboard exchange the last local copy.
var (
	globalClipboardMu sync.Mutex
	globalClipboard   string
)

// ClipboardGet reads the host clipboard, falling back to the last local copy.
func (ctx *Context) ClipboardGet() string {
	if ctx == nil {
		return localClipboard()
	}

	return ctx.text.clipboardGet(ctx.Host)
}

func (t *textInteraction) clipboardGet(host Host) string {
	if s, ok := host.ClipGet(); ok {
		return s
	}

	return localClipboard()
}

func localClipboard() string {
	globalClipboardMu.Lock()
	defer globalClipboardMu.Unlock()

	return globalClipboard
}

// ClipboardSet saves a local copy and updates the host clipboard when available.
func (ctx *Context) ClipboardSet(s string) {
	if ctx == nil {
		setLocalClipboard(s)

		return
	}

	ctx.text.clipboardSet(ctx.Host, s)
}

func (t *textInteraction) clipboardSet(host Host, s string) {
	setLocalClipboard(s)
	host.ClipSet(s)
}

func setLocalClipboard(s string) {
	globalClipboardMu.Lock()

	globalClipboard = s
	globalClipboardMu.Unlock()
}
