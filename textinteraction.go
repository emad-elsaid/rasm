// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
)

// textInteraction coordinates the focused editor, its overlays and platform services.
type textInteraction struct {
	selection selectionOverlay
	menu      *Base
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
		ctx.IME.Commit()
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

	if ctx.IME.Composing() && (text != "" || input.KeysymIs(key, "Escape")) {
		return 1, true
	}

	return 0, false
}

func (t *textInteraction) run(ctx *Context, n *Base, a text.Action) {
	if n != ctx.Focus || !textMenuTarget(n) {
		return
	}

	if a == text.Paste {
		if text := ctx.Clipboard.Get(); text != "" && n == ctx.Focus {
			ctx.Key(text, "Paste", 0)
		}

		return
	}

	mods := input.Ctrl
	if a == text.Delete {
		mods = 0
	}

	ctx.Key("", a.Key(), mods)
}

func textMenuTarget(n *Base) bool {
	if n == nil || !n.Enabled() || !n.Has(CapTextInput|CapMultilineInput) {
		return false
	}

	return !n.Has(CapNoIme) || activeEdit(n) != nil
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

	ctx.IME.Commit()

	undo, redo := ctx.History.Depth()
	selected := false

	if editor, ok := n.Widget.(interface{ EditDepth() (int, int) }); ok {
		undo, redo = editor.EditDepth()
	}

	if editor, ok := n.Widget.(interface{ HasSelection() bool }); ok {
		selected = editor.HasSelection()
	}

	item := func(a text.Action, enabled bool) MenuItem {
		return MenuItem{
			Text: string(a), Shortcut: a.Shortcut(), Checked: -1, Enabled: scalar.Btoi(enabled),
			Fn: func(any) { t.run(ctx, n, a) },
		}
	}

	return []MenuItem{
		item(text.Undo, undo > 0), item(text.Redo, redo > 0),
		{Text: "-"},
		item(text.Cut, selected), item(text.Copy, selected), item(text.Paste, true), item(text.Delete, selected),
		{Text: "-"},
		item(text.SelectAll, true),
	}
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

	s.menu = [4]image.Rectangle{}

	r := max(4, scalar.IRound(9*ctx.Scale()))
	caret := s.Place(c, r, ctx.WinW, ctx.WinH)

	if !c.CaretValid {
		return
	}

	for i, p := range [2]image.Rectangle{caret, c.Anchor} {
		if p.Dy() == 0 || ctx.HitAt(p.Min.X, p.Min.Y+p.Dy()/2) != s.owner {
			s.Bounds[i] = image.Rectangle{}

			continue
		}

		box := s.Bounds[i]
		color := rd.Theme.Cursor
		rd.Fill(float32(p.Min.X), float32(p.Min.Y), float32(max(1, r/5)), float32(p.Dy()), color)
		rd.RoundBox(
			float32(box.Min.X),
			float32(box.Min.Y),
			float32(box.Dx()),
			float32(box.Dy()),
			float32(r),
			CnrAll,
			colors.RGBA(color),
		)
	}

	selected := c.Anchor.Dy() > 0
	menu := ctx.touch.State == TouchIdle || s.action != 0

	if (selected || s.held) && s.Bounds[0].Dx() > 0 && menu {
		t.drawMenu(ctx, rd, caret, c.Anchor)
	}
}

func (t *textInteraction) drawMenu(ctx *Context, rd *Renderer, caret, anchor image.Rectangle) {
	labels := text.TouchActions()
	first := 0

	if anchor.Dy() == 0 {
		first = 2
		anchor = caret
	}

	h := scalar.IRound(40 * ctx.Scale())

	if t.selection.content == nil {
		t.selection.content = new(overlayLines)
	}

	content := t.selection.content

	var widths [4]int

	width := 0

	for i, label := range labels[first:] {
		widths[i] = scalar.IRound(content.line(i).Width(rd, string(label))) + h/2

		width += widths[i]
	}

	content.trim(len(labels) - first)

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

	palette := rd.Theme.MenuBack
	rd.RoundBox(float32(x), float32(y), float32(width), float32(h), float32(h)/5, CnrAll, colors.RGBA(palette.Inner))

	for i, label := range labels[first:] {
		r := Pixels(x, y, widths[i], h)

		t.selection.menu[first+i] = r

		line := content.line(i)
		Arrange(line.Caption.owner, float32(x), float32(y), float32(widths[i]), float32(h), rd)
		line.Plain(r, string(label), palette.Text, AlignCenter, 0)
		drawTreeWith(line.Caption.owner, rd, line)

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

	if s.action == 0 && !s.Hit(imeComp(s.owner), x, y, scalar.IRound(22*ctx.Scale())) {
		t.hide(ctx)

		return false
	}

	return true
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

		if s.Reverse {
			editor.ReverseSelection()

			s.Reverse = false
		}

		e := ctx.makeEvent(
			n,
			scalar.IRound(c.x)+s.Offset.X,
			scalar.IRound(c.y)+s.Offset.Y,
			input.FromTouch|input.Button1,
		)
		editor.Drag(&e)

		if s.Collapsed {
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

	action := text.TouchActions()[s.action-1]
	n := s.owner
	t.run(ctx, n, action)

	if action == text.SelectAll && ctx.Focus == n {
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
