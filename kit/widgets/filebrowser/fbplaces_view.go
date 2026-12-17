// The tools-region place list (template_list over FILEBROWSER_UL_dir).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import "github.com/emad-elsaid/bui-go/kit"

type fbPlacesView struct {
	f   *fileBrowser
	cat FBCategory
}

// Fsmenu displays one category of file browser places.
type Fsmenu struct {
	kit.Base
	kit.HoverIndex

	view fbPlacesView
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
	pv := w.view
	rows := max(1, len(pv.f.places[pv.cat]))

	return 6 * rd.Unit(), rows*rd.Unit() + 2*fbPlacesPadPx(rd)
}

func fbPlacesRowAt(n *Fsmenu, y int) int {
	pv := n.view
	rd := kit.RendererOf(n)
	pad := fbPlacesPadPx(rd)
	i := (y - n.Y - pad) / rd.Unit()
	if y >= n.Y+pad && i < len(pv.f.places[pv.cat]) {
		return i
	}

	return -1
}

// fbPlacesHot is the hovered row, -1 once the list changed under it.
func fbPlacesHot(n *Fsmenu) int {
	pv := n.view
	places := pv.f.places[pv.cat]
	if n.Hot < 0 || n.Hot >= len(places) || places[n.Hot].Path != n.Desc {
		return -1
	}

	return n.Hot
}

// Draw paints the places in panel order with their icons and labels.
func (w *Fsmenu) Draw(rd *kit.Renderer) {
	pv := w.view
	places := pv.f.places[pv.cat]
	u := rd.Unit()
	pad := fbPlacesPadPx(rd)
	r := kit.NodeRect(w)
	box := rd.Theme.Box
	rd.WidgetBox(&box, r, kit.CnrAll, nil)

	for i, pl := range places {
		row := kit.R(w.X+pad, w.Y+pad+i*u, w.W-2*pad, u)
		active := pl.Path == pv.f.dir // the current folder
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
			w.Desc = w.view.f.places[w.view.cat][i].Path // tooltip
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
	pv := w.view
	i := fbPlacesRowAt(w, e.Y)
	if i < 0 {
		return 0
	}
	fbNavigate(pv.f, pv.f.places[pv.cat][i].Path, true)

	return 1
}

// Key is file.bookmark_delete / file.reset_recent on the hovered
// row: Delete or X.
func (w *Fsmenu) Key(e *kit.InputEvent) int {
	pv := w.view
	removable := pv.cat == FBCatBookmarks || pv.cat == FBCatRecent
	hot := fbPlacesHot(w)
	if !removable || hot < 0 ||
		!kit.KeysymIs(e.Keysym, "Delete") && !kit.KeysymIs(e.Keysym, "x") {
		return 0 // bubbles up to the browser's keymap
	}
	fbPlaceRemove(pv.f, pv.cat, hot)
	w.Hot = -1
	fbSaveBookmarks(pv.f)
	kit.Relayout(w)
	kit.Invalidate(w)

	return 1
}

// fbPlacesViewNew creates one list per category, in the panels' bodies.
func fbPlacesViewNew(f *fileBrowser, cat FBCategory) *Fsmenu {
	w := &Fsmenu{view: fbPlacesView{f: f, cat: cat}}
	kit.InitBase(w, &w.HoverIndex)

	return w
}
