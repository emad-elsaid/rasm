// SPDX-License-Identifier: GPL-3.0-or-later

// Package selectionhandles presents draggable text endpoints and a touch toolbar.
package selectionhandles

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets/selectionmenu"
)

type editor interface {
	rasm.Widget
	rasm.IMEProvider
	rasm.Dragger
	rasm.DoublePresser
	SelectingText() bool
	ReverseSelection()
	CollapseSelection()
}

// SelectionHandles keeps touch drags anchored to the editor's caret and anchor.
type SelectionHandles struct {
	rasm.Base

	Owner              rasm.Widget
	editor             editor
	menu               selectionmenu.SelectionMenu
	offset             image.Point
	caret, anchor      image.Rectangle
	bounds             [2]image.Rectangle
	reverse, collapsed bool
	held, dragging     bool
	checkingOwner      bool
}

// Init binds the selectionhandles at its final address.
func (w *SelectionHandles) Init() {
	if w.Widget() != nil {
		return
	}

	w.editor = rasm.As[editor](w.Owner)
	if w.editor == nil {
		panic("selectionhandles: missing editor")
	}

	w.menu.Editor = w.editor
	rasm.InitBase(w)
	w.menu.SetLayoutVisible(false)
}

// ChildCount includes the toolbar even while hidden.
func (*SelectionHandles) ChildCount() int {
	return 1
}

// Child returns the editing toolbar at index zero.
func (w *SelectionHandles) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.menu
	}

	return nil
}

// Metadata identifies the selection overlay.
func (*SelectionHandles) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "selectionhandles"}
}

// Hit gives toolbar actions priority over nearby handles.
func (w *SelectionHandles) Hit(x, y int) *rasm.Base {
	if w.checkingOwner || w.composition() == nil {
		return nil
	}

	if target := rasm.Hit(&w.menu, x, y); target != nil {
		return target
	}

	if w.nearest(x, y) >= 0 {
		return &w.Base
	}

	return nil
}

// Press starts a handle drag without moving the caret.
func (w *SelectionHandles) Press(e *input.Event) int {
	c := w.composition()
	i := w.nearest(e.X, e.Y)

	if c == nil || i < 0 {
		return 0
	}

	w.reverse, w.collapsed = i == 1, c.Anchor.Dy() == 0
	w.offset = image.Pt(c.CaretX-e.X, c.CaretY+c.CaretH/2-e.Y)

	if w.reverse {
		w.offset = image.Pt(c.Anchor.Min.X-e.X, c.Anchor.Min.Y+c.Anchor.Dy()/2-e.Y)
	}

	w.dragging = true

	return 1
}

// Dbl delegates word selection to the editor after a long press.
func (w *SelectionHandles) Dbl(e *input.Event) int {
	w.held = true

	return w.editor.Dbl(e)
}

// Drag moves the selected endpoint using the editor's own layout.
func (w *SelectionHandles) Drag(e *input.Event) int {
	if !w.dragging || w.composition() == nil {
		return 0
	}

	if w.reverse {
		w.editor.ReverseSelection()

		w.reverse = false
	}

	n := rasm.BaseOf(w.editor)
	drag := *e

	drag.X += w.offset.X
	drag.Y += w.offset.Y

	drag.Lx, drag.Ly = drag.X-n.X, drag.Y-n.Y
	drag.Inside = n.Contains(drag.X, drag.Y)
	w.editor.Drag(&drag)

	if w.collapsed {
		w.editor.CollapseSelection()
	}

	n.Invalidate()

	return 1
}

// Release shows the actions for the resulting range.
func (w *SelectionHandles) Release(*input.Event) int {
	w.dragging = false
	rasm.BaseOf(w.editor).Invalidate()

	return 1
}

// Placed updates touch controls after ordinary placement.
func (w *SelectionHandles) Placed(rd *rasm.Renderer) {
	if ctx := w.Ctx(); ctx != nil {
		ctx.IME.Watch(w)
	}

	w.PlaceIME(rd)
}

// PlaceIME updates touch controls from the editor's current geometry.
func (w *SelectionHandles) PlaceIME(rd *rasm.Renderer) {
	caret, anchor, bounds, visible := w.caret, w.anchor, w.bounds, w.menu.Visible()
	w.placeControls(rd)

	if w.caret != caret || w.anchor != anchor || w.bounds != bounds || w.menu.Visible() != visible {
		w.Invalidate()
	}
}

// DrawTree paints the placed handles and toolbar.
func (w *SelectionHandles) DrawTree(rd *rasm.Renderer) {
	ctx := w.Ctx()
	if ctx == nil || w.composition() == nil {
		return
	}

	radius := max(4, scalar.IRound(9*ctx.Scale()))

	for i, p := range [2]image.Rectangle{w.caret, w.anchor} {
		box := w.bounds[i]
		if box.Empty() {
			continue
		}

		color := rd.Theme.Cursor
		rd.Fill(float32(p.Min.X), float32(p.Min.Y), float32(max(1, radius/5)), float32(p.Dy()), color)
		rd.RoundBox(
			float32(box.Min.X),
			float32(box.Min.Y),
			float32(box.Dx()),
			float32(box.Dy()),
			float32(radius),
			rasm.CnrAll,
			colors.RGBA(color),
		)
	}

	rasm.DrawTree(&w.menu, rd)
}

func (w *SelectionHandles) placeControls(rd *rasm.Renderer) {
	ctx := w.Ctx()
	c := w.composition()

	w.caret, w.anchor, w.bounds = image.Rectangle{}, image.Rectangle{}, [2]image.Rectangle{}

	if ctx == nil || c == nil {
		w.menu.SetLayoutVisible(false)

		return
	}

	radius := max(4, scalar.IRound(9*ctx.Scale()))

	w.caret, w.bounds = w.place(c, radius, ctx)
	w.anchor = c.Anchor

	selected := c.Anchor.Dy() > 0
	showMenu := (selected || w.held) && !w.dragging && (ctx.Grab == nil || ctx.Grab.IsWithin(&w.menu.Base))

	if !showMenu || w.bounds[0].Empty() || w.Ctx() != ctx {
		w.menu.SetLayoutVisible(false)

		return
	}

	w.placeMenu(rd, w.caret, w.anchor)
}

func (w *SelectionHandles) composition() *text.Composition {
	c := w.editor.Ime()
	if c == nil || !c.CaretValid || c.Composing || !w.editor.SelectingText() {
		return nil
	}

	return c
}

func (w *SelectionHandles) placeMenu(rd *rasm.Renderer, caret, anchor image.Rectangle) {
	ctx := w.Ctx()
	w.menu.SetSelected(anchor.Dy() > 0)

	if w.Ctx() != ctx {
		return
	}

	if anchor.Dy() == 0 {
		anchor = caret
	}

	mw, mh := rasm.NaturalAtWidth(&w.menu, rd, 0)
	width, h := int(mw), int(mh)

	if width > ctx.WinW {
		w.menu.SetLayoutVisible(false)

		return
	}

	x := scalar.Clamp((caret.Min.X+anchor.Min.X-width)/2, 0, ctx.WinW-width)
	y := min(caret.Min.Y, anchor.Min.Y) - h - h/4

	if y < 0 {
		y = max(caret.Max.Y, anchor.Max.Y) + h*3/4
	}

	if y+h > ctx.WinH {
		w.menu.SetLayoutVisible(false)

		return
	}

	w.menu.SetLayoutVisible(true)
	rasm.Arrange(&w.menu, float32(x), float32(y), mw, mh, rd)
}

// place positions the handles below the endpoints and returns the caret in window pixels.
func (w *SelectionHandles) place(
	c *text.Composition,
	r int,
	ctx *rasm.Context,
) (caret image.Rectangle, bounds [2]image.Rectangle) {
	owner := rasm.BaseOf(w.editor)
	mounted := owner.Ctx() == ctx

	w.checkingOwner = true

	defer func() { w.checkingOwner = false }()

	caret = image.Rect(c.CaretX, c.CaretY, c.CaretX+1, c.CaretY+c.CaretH)

	first := caret.Min.Y < c.Anchor.Min.Y || caret.Min.Y == c.Anchor.Min.Y && caret.Min.X < c.Anchor.Min.X

	for i, p := range [2]image.Rectangle{caret, c.Anchor} {
		if p.Dy() == 0 || mounted && ctx.HitAt(p.Min.X, p.Min.Y+p.Dy()/2) != owner {
			continue
		}

		x, y := p.Min.X, p.Max.Y

		if c.Anchor.Dy() > 0 {
			if (i == 0) == first {
				x -= r
			} else {
				x += r
			}
		}

		x = scalar.Clamp(x, r, ctx.WinW-r)
		y = min(y, ctx.WinH-2*r)
		bounds[i] = image.Rect(x-r, y, x+r, y+2*r)
	}

	return caret, bounds
}

func (w *SelectionHandles) nearest(x, y int) int {
	c, ctx := w.composition(), w.Ctx()
	if c == nil || ctx == nil {
		return -1
	}

	_, bounds := w.place(c, max(4, scalar.IRound(9*ctx.Scale())), ctx)
	radius := scalar.IRound(22 * ctx.Scale())
	best, hit := radius*radius, -1

	for i, r := range bounds {
		if r.Dx() == 0 || y < r.Min.Y-r.Dy()/4 {
			continue
		}

		dx, dy := r.Min.X+r.Dx()/2-x, r.Min.Y+r.Dy()/2-y
		if d := dx*dx + dy*dy; d <= best {
			hit, best = i, d
		}
	}

	return hit
}
