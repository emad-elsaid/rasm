// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"
	"unicode/utf8"

	uicolor "github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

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
	f.Invalidate()
}

func (t *textInteraction) key(ctx *Context, text, key string, mods int) (int, bool) {
	if t.menu != nil {
		if mods&input.Ctrl == 0 && !input.KeysymIs(key, "Delete") {
			return ctx.popupKey(&input.Event{Text: text, Keysym: key, Mods: mods}), true
		}

		ctx.Popups.CloseAfter(ctx.Popups.At(ctx.Popups.Index(t.menu) - 1))
	}

	if ctx.ImeComposing() && (text != "" || input.KeysymIs(key, "Escape")) {
		return 1, true
	}

	return 0, false
}

func (t *textInteraction) run(ctx *Context, n *Base, a editAction) {
	if n != ctx.Focus || !textMenuTarget(n) {
		return
	}

	if a == editPaste {
		if text := ctx.Clipboard.Get(); text != "" && n == ctx.Focus {
			ctx.Key(text, "Paste", 0)
		}

		return
	}

	mods := input.Ctrl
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

	if top := ctx.Popups.At(ctx.Popups.Len() - 1); top != nil && top.Parent == target {
		t.menu = top
	}
}

func (t *textInteraction) items(ctx *Context, n *Base, x, y int) []MenuItem {
	if !textMenuTarget(n) || n.Ctx() != ctx {
		return nil
	}

	if ctx.Focus != n {
		if p, ok := n.Widget.(Presser); ok {
			e := ctx.makeEvent(n, x, y, input.Button3)

			e.Button = 3
			p.Press(&e)
		}
	}

	if ctx.Focus != n {
		return nil
	}

	t.commit(ctx)

	undo, redo := ctx.History.Depth()
	selected := false

	if te := activeEdit(n); te != nil {
		_, _, selected = te.selection()
		undo, redo = te.Undo.Depth()
	} else if editor, ok := n.Widget.(interface{ HasSelection() bool }); ok {
		selected = editor.HasSelection()
	}

	item := func(a editAction, enabled bool) MenuItem {
		return MenuItem{
			Text: string(a), Shortcut: a.shortcut(), Checked: -1, Enabled: scalar.Btoi(enabled),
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

	f.Invalidate()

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
	next.state.Restart = scalar.Btoi(restart)

	return next.state, changed
}

func (t *textInteraction) show(ctx *Context) {
	if _, ok := ctx.Focus.Widget.(SelectionEditor); !ok || imeComp(ctx.Focus) == nil {
		return
	}

	t.selection = selectionOverlay{owner: ctx.Focus}
	ctx.Focus.Invalidate()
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
	if n == nil || n != ctx.Focus || ctx.Modal != nil || len(ctx.Popups.items) != 0 {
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

	s.handles = [2]image.Rectangle{}
	s.menu = [4]image.Rectangle{}

	if !c.CaretValid {
		return
	}

	caret := Pixels(c.CaretX, c.CaretY, 1, c.CaretH)
	selected := c.anchor.Dy() > 0
	caretFirst := caret.Min.Y < c.anchor.Min.Y || caret.Min.Y == c.anchor.Min.Y && caret.Min.X < c.anchor.Min.X

	r := max(4, scalar.IRound(9*ctx.Scale()))
	for i, p := range [2]image.Rectangle{caret, c.anchor} {
		if p.Dy() == 0 || ctx.hitAll(p.Min.X, p.Min.Y+p.Dy()/2) != s.owner {
			continue
		}

		x, y := p.Min.X, p.Max.Y

		if selected {
			if (i == 0) == caretFirst {
				x -= r
			} else {
				x += r
			}
		}

		x = scalar.ClampI(x, r, ctx.WinW-r)
		y = min(y, ctx.WinH-2*r)
		s.handles[i] = Pixels(x-r, y, 2*r, 2*r)

		color := rd.Theme.Cursor
		rd.Fill(float32(p.Min.X), float32(p.Min.Y), float32(max(1, r/5)), float32(p.Dy()), color)
		rd.RoundBox(float32(x-r), float32(y), float32(2*r), float32(2*r), float32(r), CnrAll, uicolor.RGBA(color))
	}

	menu := ctx.touch.State == TouchIdle || s.action != 0
	if (selected || s.held) && s.handles[0].Dx() > 0 && menu {
		t.drawMenu(ctx, rd, caret, c.anchor)
	}
}

func (t *textInteraction) drawMenu(ctx *Context, rd *Renderer, caret, anchor image.Rectangle) {
	labels := touchActions()
	first := 0

	if anchor.Dy() == 0 {
		first = 2
		anchor = caret
	}

	h := scalar.IRound(40 * ctx.Scale())

	width := 0
	for _, label := range labels[first:] {
		width += scalar.IRound(rd.TextWidth(string(label), false)) + h/2
	}

	if width > ctx.WinW {
		return
	}

	x := scalar.ClampI((caret.Min.X+anchor.Min.X-width)/2, 0, ctx.WinW-width)
	y := min(caret.Min.Y, anchor.Min.Y) - h - h/4

	if y < 0 {
		y = max(caret.Max.Y, anchor.Max.Y) + h*3/4
	}

	if y+h > ctx.WinH {
		return
	}

	colors := rd.Theme.MenuBack
	rd.RoundBox(float32(x), float32(y), float32(width), float32(h), float32(h)/5, CnrAll, uicolor.RGBA(colors.Inner))

	for i, label := range labels[first:] {
		r := Pixels(x, y, scalar.IRound(rd.TextWidth(string(label), false))+h/2, h)

		t.selection.menu[first+i] = r
		rd.TextInPad(r, string(label), colors.Text, AlignCenter, false, 0)

		x = r.Max.X
	}
}

func (t *textInteraction) begin(ctx *Context, c *touchContact) bool {
	if !t.active(ctx) {
		t.hide(ctx)

		return false
	}

	s := &t.selection
	x, y := scalar.IRound(c.x), scalar.IRound(c.y)

	s.action = 0
	for j, r := range s.menu {
		if image.Pt(x, y).In(r) {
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
	best := scalar.IRound(22 * ctx.Scale())

	best *= best

	hit := false

	for i, r := range s.handles {
		if r.Dx() == 0 || y < r.Min.Y-r.Dy()/4 {
			continue
		}

		dx, dy := r.Min.X+r.Dx()/2-x, r.Min.Y+r.Dy()/2-y
		if d := dx*dx + dy*dy; d <= best {
			hit, best = true, d
			s.reverse, s.collapsed = i == 1, c.anchor.Dy() == 0
			s.dx, s.dy = c.CaretX-x, c.CaretY+c.CaretH/2-y

			if s.reverse {
				s.dx, s.dy = c.anchor.Min.X-x, c.anchor.Min.Y+c.anchor.Dy()/2-y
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

		e := ctx.makeEvent(n, scalar.IRound(c.x)+s.dx, scalar.IRound(c.y)+s.dy, input.FromTouch|input.Button1)
		editor.Drag(&e)

		if s.collapsed {
			editor.CollapseSelection()
		}

		n.Invalidate()

		return 1
	})
}

func (t *textInteraction) end(ctx *Context, c *touchContact, up bool) {
	s := &t.selection
	if !t.active(ctx) {
		return
	}

	s.owner.Invalidate()

	if !up || s.action == 0 || !image.Pt(scalar.IRound(c.x), scalar.IRound(c.y)).In(s.pressed) {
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
		n.Invalidate()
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
		e := ctx.makeEvent(ctx.Grab, x, y, input.FromTouch|input.Button1)

		e.Button = 1

		return editor.Dbl(&e)
	})
}
