// SPDX-License-Identifier: GPL-3.0-or-later

// Package fsmenu displays a file browser places category.
package fsmenu

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
)

type binding = filemodel.Link

// Fsmenu displays one category of file browser places.
type Fsmenu struct {
	kit.Base
	kit.HoverIndex

	binding
}

// New creates an independent bookmarks menu.
func New() *Fsmenu {
	w := &Fsmenu{binding: filemodel.BookmarksLink()}
	kit.InitBase(w, &w.HoverIndex)

	return w
}

const fbPlacesPad = 0.2

// BindPlaces sets the browser category displayed by the menu.
func (w *Fsmenu) BindPlaces(link filemodel.Link) {
	if filemodel.Of(link) != nil {
		w.binding = link
	}
}

// WidgetInfo registers the places menu as an interactive widget.
func (w *Fsmenu) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "fsmenu", Flags: kit.ClsInteractive}
}

func fbPlacesPadPx(rd *kit.Renderer) int {
	return int(fbPlacesPad * float32(rd.Unit()))
}

// Measure reserves six UI units of width and at least one padded row.
func (w *Fsmenu) Measure(rd *kit.Renderer) (int, int) {
	f, cat := filemodel.Places(w.binding)
	rows := max(1, len(f.Places[cat]))

	return 6 * rd.Unit(), rows*rd.Unit() + 2*fbPlacesPadPx(rd)
}

func fbPlacesRowAt(n *Fsmenu, y int) int {
	f, cat := filemodel.Places(n.binding)
	rd := kit.RendererOf(n)
	pad := fbPlacesPadPx(rd)
	i := (y - n.Y - pad) / rd.Unit()
	if y >= n.Y+pad && i < len(f.Places[cat]) {
		return i
	}

	return -1
}

// fbPlacesHot is the hovered row, -1 once the list changed under it.
func fbPlacesHot(n *Fsmenu) int {
	f, cat := filemodel.Places(n.binding)
	places := f.Places[cat]
	if n.Hot < 0 || n.Hot >= len(places) || places[n.Hot].Path != n.Desc {
		return -1
	}

	return n.Hot
}

// Draw paints the places in panel order with their icons and labels.
func (w *Fsmenu) Draw(rd *kit.Renderer) {
	f, cat := filemodel.Places(w.binding)
	places := f.Places[cat]
	u := rd.Unit()
	pad := fbPlacesPadPx(rd)
	r := kit.NodeRect(w)
	box := rd.Theme.Box
	rd.WidgetBox(&box, r, kit.CnrAll, nil)

	for i, pl := range places {
		row := kit.R(w.X+pad, w.Y+pad+i*u, w.W-2*pad, u)
		active := pl.Path == f.Dir // the current folder
		st := 0
		if active {
			st |= kit.STSelect
		}
		if i == fbPlacesHot(w) && w.Hovered() {
			st |= kit.STHover
		}
		style := kit.WidgetState(&rd.Theme.ListItem, st&kit.STSelect)
		rd.WidgetListItemBut(&style, row, st)
		col := rd.Theme.ListItem.Text
		if active {
			col = rd.Theme.ListItem.TextSel
		}
		rd.TextIcon(row, pl.Label, pl.Icon, col, kit.AlignLeft, true)
	}
}

// PointerMove updates the hovered row and its path tooltip.
func (w *Fsmenu) PointerMove(e *kit.InputEvent) int {
	i := fbPlacesRowAt(w, e.Y)
	if i != w.Hot || fbPlacesHot(w) != i {
		w.Hot = i
		if i >= 0 {
			f, cat := filemodel.Places(w.binding)
			w.Desc = f.Places[cat][i].Path
		} else {
			w.Desc = ""
		}
		kit.Invalidate(w)
	}

	return 0
}

// Leave clears the row highlight.
func (w *Fsmenu) Leave() int {
	w.Hot = -1
	kit.Invalidate(w)

	return 0
}

// Press navigates to the place under the pointer.
func (w *Fsmenu) Press(e *kit.InputEvent) int {
	f, cat := filemodel.Places(w.binding)
	i := fbPlacesRowAt(w, e.Y)
	if i < 0 {
		return 0
	}
	filemodel.Navigate(f, f.Places[cat][i].Path, true)

	return 1
}

// Key handles Delete or X over bookmarks and recent directories.
func (w *Fsmenu) Key(e *kit.InputEvent) int {
	f, cat := filemodel.Places(w.binding)
	removable := cat == filemodel.FBCatBookmarks || cat == filemodel.FBCatRecent
	hot := fbPlacesHot(w)
	if !removable || hot < 0 ||
		!kit.KeysymIs(e.Keysym, "Delete") && !kit.KeysymIs(e.Keysym, "x") {
		return 0 // bubbles up to the browser's keymap
	}
	filemodel.PlaceRemove(f, cat, hot)
	w.Hot = -1
	filemodel.SaveBookmarks(f)
	kit.Relayout(w)
	kit.Invalidate(w)

	return 1
}
