// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"unicode/utf8"

	"github.com/emad-elsaid/rasm/core"
)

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

func (t *textInteraction) run(ctx *Context, n *Base, a editAction) {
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

func (t *textInteraction) ownsMenu(n *Base) bool {
	return n != nil && n == t.menu
}

func (t *textInteraction) trackMenu(ctx *Context, target *Base) {
	if target != ctx.Focus || !textMenuTarget(target) {
		return
	}

	if top := ctx.Popup(ctx.PopupCount() - 1); top != nil && top.Parent == target {
		t.menu = top
	}
}

func (t *textInteraction) items(ctx *Context, n *Base, x, y int) []MenuItem {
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

	t.commit(ctx)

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
			Text: string(a), Shortcut: a.shortcut(), Checked: -1, Enabled: core.Btoi(enabled),
			Fn: func(any) { t.run(ctx, n, a) },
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

func (t *textInteraction) compose(ctx *Context, typ int, e *ImeEvent) int {
	f := ctx.Focus
	c := imeComp(f)

	if c == nil {
		return 0
	}

	switch typ {
	case ImeCompositionStart:
		c.Composing = true
		imeCompSet(c, nil)

		// the composition replaces the selection
		if activeEdit(f) != nil {
			activeEdit(f).DeleteSelection()
		} else if c, ok := f.Widget.(SelectionDeleter); ok {
			c.DeleteSelection()
		}
	case ImeComposition:
		imeCompSet(c, e)

		if e != nil && e.Result != "" {
			// Use the key path so committed text supports undo and live change notifications.
			was := c.Composing

			c.Composing = false

			ctx.Key(e.Result, "", 0)

			c.Composing = was
		}
	case ImeCompositionEnd:
		c.Composing = false
		imeCompSet(c, nil)
	default:
		return 0
	}

	Invalidate(f)

	return 1
}

func (t *textInteraction) commit(ctx *Context) {
	f := ctx.Focus
	c := imeComp(f)

	if c == nil || !c.Composing || len(c.Text) == 0 {
		return
	}

	text := c.Text

	c.Composing = false
	imeCompSet(c, nil)
	ctx.Key(text, "", 0)
}

func (t *textInteraction) deleteSurrounding(ctx *Context, before, after int) bool {
	f := ctx.Focus
	if imeComp(f) == nil || (before <= 0 && after <= 0) {
		return false
	}

	// Widgets handle deletion directly; edit fields use the key path for undo and live changes.
	if activeEdit(f) == nil {
		c, ok := f.Widget.(SurroundingDeleter)

		return ok && c.DeleteSurrounding(before, after)
	}

	te := activeEdit(f)
	a, b := imeRuneRange(te.Text, te.Caret, before, after)
	nb := utf8.RuneCountInString(te.Text[a:te.Caret])
	na := utf8.RuneCountInString(te.Text[te.Caret:b])

	te.Anchor = -1 // surrounding deletion ignores the selection

	for range nb {
		ctx.Key("", "BackSpace", 0)
	}

	for range na {
		ctx.Key("", "Delete", 0)
	}

	return nb+na > 0
}

func (t *textInteraction) syncIME(next imeCtxState) (ImeState, bool) {
	changed := next != t.ime
	restart := next.node != nil && next.node != t.ime.node

	t.ime = next

	// Restart is a one-shot signal, not part of the cached state.
	next.state.Restart = core.Btoi(restart)

	return next.state, changed
}

func (t *textInteraction) show(ctx *Context) {
	if _, ok := ctx.Focus.Widget.(SelectionEditor); !ok || imeComp(ctx.Focus) == nil {
		return
	}

	t.selection = selectionOverlay{owner: ctx.Focus}
	Invalidate(ctx.Focus)
}

func (t *textInteraction) visible() bool {
	return t.selection.owner != nil
}

func (t *textInteraction) hide(ctx *Context) {
	if t.visible() {
		t.selection = selectionOverlay{}
		ctx.FullDirty = true
		ctx.Request()
	}
}

func (t *textInteraction) active(ctx *Context) bool {
	n := t.selection.owner
	if n == nil || n != ctx.Focus || ctx.Modal != nil || len(ctx.Popups) != 0 {
		return false
	}

	c := imeComp(n)

	return c != nil && !c.Composing
}

func (t *textInteraction) draw(ctx *Context, rd *Renderer) {
	s := &t.selection
	if !t.active(ctx) {
		*s = selectionOverlay{}

		return
	}

	c := imeComp(s.owner)

	s.handles = [2]Rect{}
	s.menu = [4]Rect{}

	if !c.CaretValid {
		return
	}

	caret := R(c.CaretX, c.CaretY, 1, c.CaretH)
	selected := c.anchor.H() > 0
	caretFirst := caret.Ymin < c.anchor.Ymin || caret.Ymin == c.anchor.Ymin && caret.Xmin < c.anchor.Xmin

	r := max(4, core.IRound(9*ctx.Scale()))
	for i, p := range [2]Rect{caret, c.anchor} {
		if p.H() == 0 || ctx.hitAll(p.Xmin, p.Ymin+p.H()/2) != s.owner {
			continue
		}

		x, y := p.Xmin, p.Ymax

		if selected {
			if (i == 0) == caretFirst {
				x -= r
			} else {
				x += r
			}
		}

		x = core.ClampI(x, r, ctx.WinW-r)
		y = min(y, ctx.WinH-2*r)
		s.handles[i] = R(x-r, y, 2*r, 2*r)

		color := rd.Theme.Cursor
		rd.Fill(float32(p.Xmin), float32(p.Ymin), float32(max(1, r/5)), float32(p.H()), color)
		rd.RoundBox(float32(x-r), float32(y), float32(2*r), float32(2*r), float32(r), CnrAll, RGBA(color))
	}

	menu := ctx.touch.State == TouchIdle || s.action != 0
	if (selected || s.held) && s.handles[0].W() > 0 && menu {
		t.drawMenu(ctx, rd, caret, c.anchor)
	}
}

func (t *textInteraction) drawMenu(ctx *Context, rd *Renderer, caret, anchor Rect) {
	labels := touchActions()
	first := 0

	if anchor.H() == 0 {
		first = 2
		anchor = caret
	}

	h := core.IRound(40 * ctx.Scale())

	width := 0
	for _, label := range labels[first:] {
		width += core.IRound(rd.TextWidth(string(label), false)) + h/2
	}

	if width > ctx.WinW {
		return
	}

	x := core.ClampI((caret.Xmin+anchor.Xmin-width)/2, 0, ctx.WinW-width)
	y := min(caret.Ymin, anchor.Ymin) - h - h/4

	if y < 0 {
		y = max(caret.Ymax, anchor.Ymax) + h*3/4
	}

	if y+h > ctx.WinH {
		return
	}

	colors := rd.Theme.MenuBack
	rd.RoundBox(float32(x), float32(y), float32(width), float32(h), float32(h)/5, CnrAll, RGBA(colors.Inner))

	for i, label := range labels[first:] {
		r := R(x, y, core.IRound(rd.TextWidth(string(label), false))+h/2, h)

		t.selection.menu[first+i] = r
		rd.TextInPad(r, string(label), colors.Text, AlignCenter, false, 0)

		x = r.Xmax
	}
}

func (t *textInteraction) begin(ctx *Context, c *touchContact) bool {
	if !t.active(ctx) {
		t.hide(ctx)

		return false
	}

	s := &t.selection
	x, y := core.IRound(c.x), core.IRound(c.y)

	s.action = 0
	for j, r := range s.menu {
		if r.Inside(x, y) {
			s.action = j + 1
			s.pressed = r
		}
	}

	if s.action == 0 && !t.hitHandle(ctx, x, y) {
		t.hide(ctx)

		return false
	}

	return true
}

func (t *textInteraction) hitHandle(ctx *Context, x, y int) bool {
	s := &t.selection
	c := imeComp(s.owner)
	best := core.IRound(22 * ctx.Scale())

	best *= best

	hit := false

	for i, r := range s.handles {
		if r.W() == 0 || y < r.Ymin-r.H()/4 {
			continue
		}

		dx, dy := r.Xmin+r.W()/2-x, r.Ymin+r.H()/2-y
		if d := dx*dx + dy*dy; d <= best {
			hit, best = true, d
			s.reverse, s.collapsed = i == 1, c.anchor.H() == 0
			s.dx, s.dy = c.CaretX-x, c.CaretY+c.CaretH/2-y

			if s.reverse {
				s.dx, s.dy = c.anchor.Xmin-x, c.anchor.Ymin+c.anchor.H()/2-y
			}
		}
	}

	return hit
}

func (t *textInteraction) move(ctx *Context, c *touchContact) int {
	s := &t.selection
	if !t.active(ctx) || s.action != 0 {
		return 1
	}

	return ctx.inputEntry(func() int {
		n := s.owner
		editor, ok := n.Widget.(SelectionEditor)

		if !ok {
			return 0
		}

		if s.reverse {
			editor.ReverseSelection()

			s.reverse = false
		}

		e := ctx.makeEvent(n, core.IRound(c.x)+s.dx, core.IRound(c.y)+s.dy, FromTouch|Button1)
		editor.Drag(&e)

		if s.collapsed {
			editor.CollapseSelection()
		}

		Invalidate(n)

		return 1
	})
}

func (t *textInteraction) end(ctx *Context, c *touchContact, up bool) {
	s := &t.selection
	if !t.active(ctx) {
		return
	}

	Invalidate(s.owner)

	if !up || s.action == 0 || !s.pressed.Inside(core.IRound(c.x), core.IRound(c.y)) {
		return
	}

	action := touchActions()[s.action-1]
	n := s.owner
	t.run(ctx, n, action)

	if action == editSelectAll && ctx.Focus == n {
		t.show(ctx)
	}
}

func (t *textInteraction) press(ctx *Context) bool {
	if touchEditor(ctx) == nil {
		return false
	}

	t.show(ctx)

	return true
}

func (t *textInteraction) release() {
	if n := t.selection.owner; n != nil {
		Invalidate(n)
	}
}

func (t *textInteraction) withinSlop(ctx *Context, c *touchContact) bool {
	if ctx.Dragging || touchEditor(ctx) == nil {
		return false
	}

	dx, dy := c.x-ctx.touch.DownX, c.y-ctx.touch.DownY
	slop := touchSlopDP * ctx.Scale()

	return dx*dx+dy*dy <= slop*slop
}

func (t *textInteraction) hold(ctx *Context, x, y int) {
	editor := touchEditor(ctx)
	if editor == nil {
		return
	}

	t.selection.held = true

	ctx.inputEntry(func() int {
		e := ctx.makeEvent(ctx.Grab, x, y, FromTouch|Button1)

		e.Button = 1

		return editor.Dbl(&e)
	})
}
