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
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Fsmenu displays one category of file browser places.
type Fsmenu struct {
	rasm.Base
	layout   flex.Layout
	browser  *filelist.Browser
	category filelist.FBCategory
	unwatch  func()
}

// Init binds the fsmenu at its final address.
func (w *Fsmenu) Init() {
	if w.Widget() != nil {
		return
	}

	w.layout = flex.Layout{
		Direction: flex.Column, Spacing: flex.NoGap,
		Resolve: func(rd *rasm.Renderer, _, _, _ *rasm.Base, item flex.Item) flex.Item {
			item.MinHeight, item.MaxHeight = rd.LayoutUnit(), rd.LayoutUnit()

			return item
		},
	}
	w.layout.Bind(w, nil)
	w.layout.SetPaddingUnits(0.2)
	w.BindPlaces(&filelist.Browser{Active: -1, Anchor: -1}, filelist.FBCatBookmarks)
}

// BindPlaces displays a category and disconnects the previous one.
func (w *Fsmenu) BindPlaces(f *filelist.Browser, cat filelist.FBCategory) {
	if f == nil || cat < 0 || cat >= filelist.FBCatNum {
		return
	}

	if w.browser == f && w.category == cat {
		return
	}

	w.Destroy()

	w.browser, w.category = f, cat
	w.unwatch = f.WatchPlaces(cat, &w.Base)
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
}

// Places returns the displayed directory state and category.
func (w *Fsmenu) Places() (*filelist.Browser, filelist.FBCategory) {
	return w.browser, w.category
}

// WidgetInfo registers the places menu as an interactive widget.
func (w *Fsmenu) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "fsmenu", Flags: rasm.ClsInteractive}
}

// Measure reserves six UI units of width and at least one padded row.
func (w *Fsmenu) Measure(rd *rasm.Renderer) (width, height float32) {
	f, cat := w.Places()
	rows := max(1, len(f.Places[cat]))
	u := rd.LayoutUnit()

	return 6 * u, float32(rows)*u + 2*w.layout.Inset(rd)
}

// Arrange replaces changed rows so a pending click cannot navigate to a different path.
func (w *Fsmenu) Arrange(rd *rasm.Renderer) {
	f, cat := w.Places()
	places := f.Places[cat]

	for w.ChildCount() > len(places) {
		w.ChildBase(w.ChildCount() - 1).Free()
	}

	if len(places) == 0 {
		return
	}

	for i, pl := range places {
		b := rasm.As[*button.Button](w.Child(i))
		if b == nil || b.TooltipText() != pl.Path || b.DisplayText() != pl.Label || b.Icon != pl.Icon {
			if b != nil {
				b.Free()
			}

			b = rasm.Init(&button.Button{
				Caption:   text.Text{Text: pl.Label},
				Icon:      pl.Icon,
				Tooltip:   tooltip.Text(pl.Path),
				PassEnter: true,
				OnClick:   func() { w.navigate(i, pl.Path) },
			})

			w.layout.AddAt(b, i)
		}
	}

	w.layout.Arrange(rd)
}

// DrawTree uses the browser's list colors and left alignment for place buttons.
func (w *Fsmenu) DrawTree(rd *rasm.Renderer) {
	f, _ := w.Places()
	box := rd.Theme.Box
	rd.Box(rasm.NodeRect(w), rasm.CnrAll, &box)

	for i, kid := range w.ChildBases() {
		b := rasm.As[*button.Button](kid)
		row := rasm.NodeRect(b)
		state := scalar.Btoi(b.TooltipText() == f.Dir)*rasm.STSelect | scalar.Btoi(b.Hovered())*rasm.STHover
		col := list.DrawItem(rd, i, row, state)
		b.DrawRow(rd, col)
	}
}

func fbPlacesHot(n *Fsmenu) int {
	f, cat := n.Places()
	for i, b := range n.ChildBases() {
		if b.Hovered() && i < len(f.Places[cat]) && f.Places[cat][i].Path == tooltip.Of(b) {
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

	f.PlaceRemove(cat, hot)
	f.SaveBookmarks()

	return 1
}

func (w *Fsmenu) navigate(i int, path string) {
	f, cat := w.Places()
	if i < len(f.Places[cat]) && f.Places[cat][i].Path == path {
		f.Navigate(path, true)
	}
}
