// SPDX-License-Identifier: GPL-3.0-or-later

// Package selectionmenu composes editing commands for touch and desktop menus.
package selectionmenu

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	editing "github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// SelectionMenu displays actions for the focused editor without taking focus.
type SelectionMenu struct {
	rasm.Base

	Editor  rasm.Widget
	layout  flex.Layouter
	buttons [4]button.Button
}

// Init binds the selectionmenu at its final address.
func (w *SelectionMenu) Init() {
	if w.Widget() != nil {
		return
	}

	if rasm.BaseOf(w.Editor) == nil {
		panic("selectionmenu: missing editor")
	}

	owner := rasm.BaseOf(w.Editor)

	for i, action := range [...]editing.Action{editing.Cut, editing.Copy, editing.Paste, editing.SelectAll} {
		b := &w.buttons[i]

		b.String = string(action)
		b.Flat = true

		b.OnClick = func() {
			if ctx := owner.Ctx(); ctx != nil && ctx.Focus == owner {
				run(ctx, owner, action)

				if action == editing.SelectAll && ctx.Focus == owner {
					ctx.ShowTouchOverlay()
				}
			}
		}
	}

	w.layout = flex.Layouter{Spacing: flex.NoGap, Resolve: actionSize}
	w.layout.Bind(w, nil)
}

// ChildCount includes every editing action.
func (w *SelectionMenu) ChildCount() int {
	return len(w.buttons)
}

// Child returns an action button in toolbar order.
func (w *SelectionMenu) Child(i int) rasm.Widget {
	if i >= 0 && i < len(w.buttons) {
		return &w.buttons[i]
	}

	return nil
}

// Metadata identifies the touch toolbar.
func (*SelectionMenu) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "selectionmenu"}
}

// SetSelected makes cut and copy available only for a nonempty range.
func (w *SelectionMenu) SetSelected(selected bool) {
	if w.ChildBase(0).Visible() == selected {
		return
	}

	w.ChildBase(0).SetLayoutVisible(selected)
	w.ChildBase(1).SetLayoutVisible(selected)
	w.Relayout()
	w.Invalidate()
}

// Layout reserves half a row of horizontal padding per caption.
func (w *SelectionMenu) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	height = float32(touchRow(rd))

	_, row := limits.Clamp(0, height)

	limits.MinHeight, limits.MaxHeight = row, row
	width, _ = w.layout.Layout(rd, limits)

	return width, height
}

// DrawTree paints the common surface and the button captions in menu colors.
func (w *SelectionMenu) DrawTree(rd *rasm.Renderer) {
	rd.RoundBox(
		float32(w.X),
		float32(w.Y),
		float32(w.W),
		float32(w.H),
		float32(touchPaddingRow(rd))/5,
		rasm.CnrAll,
		colors.RGBA(rd.Theme.MenuBack.Inner),
	)

	for _, child := range w.ChildBases() {
		if child.Visible() {
			rasm.As[*button.Button](child).DrawCaption(rd, rd.Theme.MenuBack.Text)
		}
	}
}

// Items returns nil for non-editors and an empty menu if focus transfer cancels the request.
func Items(n *rasm.Base, x, y int) []rasm.MenuItem {
	ctx := n.Ctx()
	if ctx == nil || !eligible(n) {
		return nil
	}

	if ctx.Focus != n {
		if p, ok := n.Widget().(rasm.Presser); ok {
			p.Press(
				&input.Event{
					X:      x,
					Y:      y,
					Lx:     x - n.X,
					Ly:     y - n.Y,
					Inside: n.Contains(x, y),
					Button: 3,
					Mods:   input.Button3,
				},
			)
		}
	}

	if ctx.Focus != n {
		return []rasm.MenuItem{}
	}

	ctx.IME.Commit()

	if ctx.Focus != n {
		return []rasm.MenuItem{}
	}

	undo, redo := ctx.History.Depth()
	if editor, ok := n.Widget().(interface{ EditDepth() (int, int) }); ok {
		undo, redo = editor.EditDepth()
	}

	selected := false
	if editor, ok := n.Widget().(interface{ HasSelection() bool }); ok {
		selected = editor.HasSelection()
	}

	item := func(a editing.Action, enabled bool) rasm.MenuItem {
		return rasm.MenuItem{
			Text:     string(a),
			Shortcut: a.Shortcut(),
			Checked:  -1,
			Enabled:  scalar.Btoi(enabled),
			Fn:       func(any) { run(ctx, n, a) },
		}
	}

	return []rasm.MenuItem{
		item(editing.Undo, undo > 0), item(editing.Redo, redo > 0),
		{Text: "-"},
		item(editing.Cut, selected), item(editing.Copy, selected),
		item(editing.Paste, true), item(editing.Delete, selected),
		{Text: "-"},
		item(editing.SelectAll, true),
	}
}

func actionSize(rd *rasm.Renderer, _, child, _ *rasm.Base, item flex.Item) flex.Item {
	caption := rasm.As[*button.Button](child).TextValue()
	textWidth := text.PlainWidth(rd, caption)
	row := touchPaddingRow(rd)
	width := scalar.IRound(textWidth) + row/2

	item.Basis = float32(width)
	item.Shrink = 1
	item.MinWidth = min(item.Basis, max(float32(row), scalar.Ceil(textWidth+4*rd.Scale())))

	return item
}

func touchRow(rd *rasm.Renderer) int {
	return max(touchPaddingRow(rd), scalar.IRound(rd.RowHeight()+2*rd.SpaceY()))
}

func touchPaddingRow(rd *rasm.Renderer) int {
	return scalar.IRound(max(40*rd.Scale(), rd.LayoutUnit()+2*rd.SpaceY()))
}

func eligible(n *rasm.Base) bool {
	if !n.Enabled() || !n.Has(rasm.FlagTextInput|rasm.FlagMultilineInput) {
		return false
	}

	if _, ok := n.Widget().(interface{ TextValue() string }); ok {
		return true
	}

	editor, ok := n.Widget().(interface{ ActiveEdit() *editing.Editor })

	return ok && editor.ActiveEdit() != nil
}

func run(ctx *rasm.Context, n *rasm.Base, a editing.Action) {
	if n != ctx.Focus || !eligible(n) {
		return
	}

	mods := input.Ctrl
	if a == editing.Delete {
		mods = 0
	}

	ctx.Key("", a.Key(), mods)
}
