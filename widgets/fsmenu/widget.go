// SPDX-License-Identifier: GPL-3.0-or-later

// Package fsmenu displays a file browser places category.
package fsmenu

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Fsmenu displays one category of file browser places.
type Fsmenu struct {
	rasm.Base

	layout   flex.Layouter
	buttons  rasm.ChildList
	browser  *filelist.Browser
	places   *filelist.FBPlaces
	category filelist.FBCategory
	unwatch  func()
}

// Init binds the fsmenu at its final address.
func (w *Fsmenu) Init() {
	if w.Widget() != nil {
		return
	}

	w.layout = flex.Layouter{
		Direction: flex.Column, Spacing: flex.NoGap,
		Resolve: func(rd *rasm.Renderer, _, _, _ *rasm.Base, item flex.Item) flex.Item {
			item.MinHeight, item.MaxHeight = rd.LayoutUnit(), rd.LayoutUnit()

			return item
		},
	}
	w.layout.Bind(w, nil, &w.buttons)
	w.layout.SetPaddingUnits(0.2)
	w.BindPlaces(&filelist.FBPlaces{}, filelist.FBCatBookmarks)
}

// BindBrowser connects the menu to the browser's navigation and places.
func (w *Fsmenu) BindBrowser(f *filelist.Browser, cat filelist.FBCategory) {
	if f == nil || cat < 0 || cat >= filelist.FBCatNum {
		return
	}

	w.BindPlaces(f.Places(), cat)

	w.browser = f
}

// BindPlaces displays a category and disconnects the previous one.
func (w *Fsmenu) BindPlaces(f *filelist.FBPlaces, cat filelist.FBCategory) {
	if f == nil || cat < 0 || cat >= filelist.FBCatNum {
		return
	}

	w.Destroy()

	w.places, w.category = f, cat
	w.unwatch = f.Watch(cat, &w.Base)
	w.Relayout()
	w.Invalidate()
}

// Destroy stops updates from the bound places category.
func (w *Fsmenu) Destroy() {
	if w.unwatch != nil {
		w.unwatch()

		w.unwatch = nil
	}

	w.browser = nil
	w.places = nil
}

// Places returns the displayed store and category.
func (w *Fsmenu) Places() (*filelist.FBPlaces, filelist.FBCategory) {
	return w.places, w.category
}

// Metadata registers the places menu as an interactive widget.
func (w *Fsmenu) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "fsmenu", Flags: rasm.ClsInteractive}
}

// Layout reserves six UI units of width and at least one padded row.
func (w *Fsmenu) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	f, cat := w.Places()
	rows := max(1, f.Len(cat))
	u := rd.LayoutUnit()

	width, height = 6*u, float32(rows)*u+2*w.layout.Inset(rd)
	if c.MinWidth == c.MaxWidth {
		cw, ch := c.Clamp(width, height)
		w.layout.Layout(rd, rasm.Tight(cw, ch))
	}

	return width, height
}

// Placed replaces changed rows so a pending click cannot navigate to a different path.
func (w *Fsmenu) Placed(*rasm.Renderer) {
	f, cat := w.Places()
	count := f.Len(cat)

	for w.ChildCount() > count {
		last := w.ChildBase(w.ChildCount() - 1)
		if !w.buttons.Remove(last) {
			return
		}

		last.Free()
	}

	changed := false

	for i := range count {
		pl := f.At(cat, i)
		b := rasm.As[*button.Button](w.Child(i))

		if b == nil || b.TooltipText() != pl.Path || b.TextValue() != pl.Label || b.Icon != pl.Icon {
			changed = true

			next := &button.Button{
				String: pl.Label, Icon: pl.Icon,

				Tooltip:   tooltip.Text(pl.Path),
				PassEnter: true,
				OnClick:   func() { w.navigate(i, pl.Path) },
			}

			if b == nil {
				w.buttons.AddAt(next, i)
			} else if w.buttons.Replace(b, next) {
				b.Free()
			}
		}
	}

	if changed {
		w.Reflow()
	}
}

// DrawTree uses the browser's list colors and left alignment for place buttons.
func (w *Fsmenu) DrawTree(rd *rasm.Renderer) {
	dir := ""
	if w.browser != nil {
		dir = w.browser.Dir()
	}

	box := rd.Theme.Box
	rd.Box(rd.Bounds.Pixels(), rasm.CnrAll, &box)

	for i, kid := range w.ChildBases() {
		b := rasm.As[*button.Button](kid)
		row := rasm.NodeRect(b).Add(rd.Offset())
		state := scalar.Btoi(b.TooltipText() == dir)*rasm.STSelect | scalar.Btoi(b.Hovered())*rasm.STHover
		col := list.DrawItem(rd, i, row, state)
		b.DrawRow(rd, col)
	}
}

func fbPlacesHot(n *Fsmenu) int {
	f, cat := n.Places()
	for i, b := range n.ChildBases() {
		if b.Hovered() && i < f.Len(cat) && f.At(cat, i).Path == tooltip.Of(b) {
			return i
		}
	}

	return -1
}

// Key handles Delete or X over bookmarks and recent directories.
func (w *Fsmenu) Key(e *input.Event) int {
	f, cat := w.Places()
	removable := cat == filelist.FBCatBookmarks || cat == filelist.FBCatRecent
	hot := fbPlacesHot(w)

	if !removable || hot < 0 ||
		!input.KeysymIs(e.Keysym, "Delete") && !input.KeysymIs(e.Keysym, "x") {
		return 0
	}

	if err := f.RemoveAndSave(cat, hot); err != nil && w.browser != nil {
		w.browser.Err = "Could not save bookmarks"
		if w.browser.List != nil {
			w.browser.List.Invalidate()
		}
	}

	return 1
}

func (w *Fsmenu) navigate(i int, path string) {
	f, cat := w.Places()
	if w.browser != nil && i < f.Len(cat) && f.At(cat, i).Path == path {
		w.browser.Navigate(path, true)
	}
}
