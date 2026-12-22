// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// SelectionEditor extends a selection using the editor's own text layout.
type SelectionEditor interface {
	Dragger
	SelectingText() bool
	ReverseSelection()
	CollapseSelection()
}

type selectionOverlay struct {
	owner              *Base
	handles            [2]Rect
	menu               [4]Rect
	action             int
	pressed            Rect
	held               bool
	dx, dy             int
	reverse, collapsed bool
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

	r := max(4, IRound(9*ctx.Scale()))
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

		x = ClampI(x, r, ctx.WinW-r)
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

	h := IRound(40 * ctx.Scale())

	width := 0
	for _, label := range labels[first:] {
		width += IRound(rd.TextWidth(string(label), false)) + h/2
	}

	if width > ctx.WinW {
		return
	}

	x := ClampI((caret.Xmin+anchor.Xmin-width)/2, 0, ctx.WinW-width)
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
		r := R(x, y, IRound(rd.TextWidth(string(label), false))+h/2, h)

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
	x, y := IRound(c.x), IRound(c.y)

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
	best := IRound(22 * ctx.Scale())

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

		e := ctx.makeEvent(n, IRound(c.x)+s.dx, IRound(c.y)+s.dy, FromTouch|Button1)
		editor.Drag(&e)

		if s.collapsed {
			editor.CollapseSelection()
		}

		Invalidate(n)

		return 1
	})
}

func touchActions() [4]editAction {
	return [...]editAction{editCut, editCopy, editPaste, editSelectAll}
}

func (t *textInteraction) end(ctx *Context, c *touchContact, up bool) {
	s := &t.selection
	if !t.active(ctx) {
		return
	}

	Invalidate(s.owner)

	if !up || s.action == 0 || !s.pressed.Inside(IRound(c.x), IRound(c.y)) {
		return
	}

	action := touchActions()[s.action-1]
	n := s.owner
	t.run(ctx, n, action)

	if action == editSelectAll && ctx.Focus == n {
		t.show(ctx)
	}
}

func touchEditor(ctx *Context) DoublePresser {
	n := ctx.Grab
	if n == nil || n != ctx.Focus || !n.Has(CapTextInput|CapMultilineInput) || n.Has(CapNoIme) {
		return nil
	}

	if editor, ok := n.Widget.(SelectionEditor); !ok || !editor.SelectingText() {
		return nil
	}

	editor, _ := n.Widget.(DoublePresser)

	return editor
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
