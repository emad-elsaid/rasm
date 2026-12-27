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
	browser  *filelist.Browser
	category filelist.FBCategory
	unwatch  func()
}

// Init binds the fsmenu at its final address.
func (w *Fsmenu) Init() {
	if w.Widget != nil {
		return
	}

	rasm.InitBase(w)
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

func fbPlacesPadPx(unit float32) float32 {
	return 0.2 * unit
}

// Measure reserves six UI units of width and at least one padded row.
func (w *Fsmenu) Measure(rd *rasm.Renderer) (width, height float32) {
	f, cat := w.Places()
	rows := max(1, len(f.Places[cat]))
	u := rd.LayoutUnit()

	return 6 * u, float32(rows)*u + 2*fbPlacesPadPx(u)
}

// Arrange replaces changed rows so a pending click cannot navigate to a different path.
func (w *Fsmenu) Arrange(rd *rasm.Renderer) {
	f, cat := w.Places()
	places := f.Places[cat]

	for len(w.Kids) > len(places) {
		w.Kids[len(w.Kids)-1].Free()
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

			b = button.New(pl.Label, button.Opt{
				Icon: pl.Icon, Tooltip: tooltip.Text(pl.Path), PassEnter: true,
				OnClick: func() { w.navigate(i, pl.Path) },
			})

			w.AddAt(b, i)
		}
	}

	u := rd.LayoutUnit()
	pad := fbPlacesPadPx(u)
	flex.Arrange(
		rd,
		w.LayoutRect,
		flex.Layout{
			Direction:   flex.Column,
			Spacing:     flex.NoGap,
			Insets:      flex.Insets{Top: pad, Left: pad, Right: pad, Bottom: pad},
			DefaultItem: flex.Item{Basis: u},
		},
		w.Kids...)
}

// DrawTree uses the browser's list colors and left alignment for place buttons.
func (w *Fsmenu) DrawTree(rd *rasm.Renderer) {
	f, _ := w.Places()
	box := rd.Theme.Box
	rd.Box(rasm.NodeRect(w), rasm.CnrAll, &box)

	for i, kid := range w.Kids {
		b := rasm.As[*button.Button](kid)
		row := rasm.NodeRect(b)
		state := scalar.Btoi(b.TooltipText() == f.Dir)*rasm.STSelect | scalar.Btoi(b.Hovered())*rasm.STHover
		col := list.DrawItem(rd, i, row, state)
		b.DrawRow(rd, col)
	}
}

func fbPlacesHot(n *Fsmenu) int {
	f, cat := n.Places()
	for i, b := range n.Kids {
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
