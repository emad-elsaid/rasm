// SPDX-License-Identifier: GPL-3.0-or-later

// Package selectionmenu composes editing commands for touch and desktop menus.
package selectionmenu

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/label"
)

// SelectionMenu displays actions for the focused editor without taking focus.
type SelectionMenu struct {
	rasm.Base
	layout flex.Layout
}

// New builds a touch toolbar for an editor.
func New(editor rasm.Widget) *SelectionMenu {
	w := &SelectionMenu{}
	w.layout.Init(w, flex.Opt{Gap: new(0), Resolve: actionSize}, nil)

	owner := rasm.BaseOf(editor)

	for _, action := range [...]text.Action{text.Cut, text.Copy, text.Paste, text.SelectAll} {
		b := button.New(string(action), button.Opt{Flat: true})

		b.OnClick = func() {
			if ctx := owner.Ctx(); ctx != nil && ctx.Focus == owner {
				run(ctx, owner, action)

				if action == text.SelectAll && ctx.Focus == owner {
					ctx.ShowTouchOverlay()
				}
			}
		}
		w.Add(b)
	}

	return w
}

// WidgetInfo identifies the touch toolbar.
func (*SelectionMenu) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "selectionmenu"}
}

// SetSelected makes cut and copy available only for a nonempty range.
func (w *SelectionMenu) SetSelected(selected bool) {
	if w.Kids[0].Visible() == selected {
		return
	}

	w.Kids[0].SetLayoutVisible(selected)
	w.Kids[1].SetLayoutVisible(selected)
	w.Relayout()
	w.Invalidate()
}

// Measure reserves half a row of horizontal padding per caption.
func (w *SelectionMenu) Measure(rd *rasm.Renderer) (float32, float32) {
	width, _ := w.layout.Measure(rd)

	return width, float32(scalar.IRound(40 * rd.Scale()))
}

// Arrange fits the visible actions into one row.
func (w *SelectionMenu) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
}

// Detached clears layout rules for a removed action.
func (w *SelectionMenu) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// DrawTree paints the common surface and the button captions in menu colors.
func (w *SelectionMenu) DrawTree(rd *rasm.Renderer) {
	rd.RoundBox(
		float32(w.X),
		float32(w.Y),
		float32(w.W),
		float32(w.H),
		float32(w.H)/5,
		rasm.CnrAll,
		colors.RGBA(rd.Theme.MenuBack.Inner),
	)

	for _, child := range w.Kids {
		if child.Visible() {
			rasm.As[*button.Button](child).DrawCaption(rd, rd.Theme.MenuBack.Text)
		}
	}
}

func actionSize(rd *rasm.Renderer, _, child, _ *rasm.Base, item flex.Item) flex.Item {
	width := scalar.IRound(label.TextWidth(rd, rasm.As[*button.Button](child).Text)) + scalar.IRound(40*rd.Scale())/2

	item.Basis = new(float32(width))

	return item
}

// Items focuses the editor at the context click and builds its desktop commands.
func Items(n *rasm.Base, x, y int) []rasm.MenuItem {
	ctx := n.Ctx()
	if ctx == nil || !eligible(n) {
		return nil
	}

	if ctx.Focus != n {
		if p, ok := n.Widget.(rasm.Presser); ok {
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
		return nil
	}

	ctx.IME.Commit()

	if ctx.Focus != n {
		return nil
	}

	undo, redo := ctx.History.Depth()
	if editor, ok := n.Widget.(interface{ EditDepth() (int, int) }); ok {
		undo, redo = editor.EditDepth()
	}

	selected := false
	if editor, ok := n.Widget.(interface{ HasSelection() bool }); ok {
		selected = editor.HasSelection()
	}

	item := func(a text.Action, enabled bool) rasm.MenuItem {
		return rasm.MenuItem{
			Text:     string(a),
			Shortcut: a.Shortcut(),
			Checked:  -1,
			Enabled:  scalar.Btoi(enabled),
			Fn:       func(any) { run(ctx, n, a) },
		}
	}

	return []rasm.MenuItem{
		item(text.Undo, undo > 0), item(text.Redo, redo > 0),
		{Text: "-"},
		item(text.Cut, selected), item(text.Copy, selected), item(text.Paste, true), item(text.Delete, selected),
		{Text: "-"},
		item(text.SelectAll, true),
	}
}

func eligible(n *rasm.Base) bool {
	if !n.Enabled() || !n.Has(rasm.CapTextInput|rasm.CapMultilineInput) {
		return false
	}

	if !n.Has(rasm.CapNoIme) {
		return true
	}

	editor, ok := n.Widget.(interface{ ActiveEdit() *text.Editor })

	return ok && editor.ActiveEdit() != nil
}

func run(ctx *rasm.Context, n *rasm.Base, a text.Action) {
	if n != ctx.Focus || !eligible(n) {
		return
	}

	if a == text.Paste {
		if value := ctx.Clipboard.Get(); value != "" && n == ctx.Focus {
			ctx.Key(value, "Paste", 0)
		}

		return
	}

	mods := input.Ctrl
	if a == text.Delete {
		mods = 0
	}

	ctx.Key("", a.Key(), mods)
}
