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
	view fbPlacesView
}

// WidgetInfo registers the places menu as an interactive widget.
func (w *Fsmenu) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "fsmenu", Flags: kit.ClsInteractive}
}

func fbPlacesOf(n *kit.Node) *fbPlacesView {
	return &n.Widget.(*Fsmenu).view
}

func fbPlacesPadPx(rd *kit.Renderer) int {
	return int(fbPlacesPad * float32(rd.Unit()))
}

// Measure reserves six UI units of width and at least one padded row.
func (w *Fsmenu) Measure(rd *kit.Renderer) (int, int) {
	n := w.BaseWidget()
	pv := fbPlacesOf(n)
	rows := max(1, len(pv.f.places[pv.cat]))

	return 6 * rd.Unit(), rows*rd.Unit() + 2*fbPlacesPadPx(rd)
}

func fbPlacesRowAt(n *kit.Node, y int) int {
	pv := fbPlacesOf(n)
	rd := kit.RendererOf(n)
	pad := fbPlacesPadPx(rd)
	i := (y - n.Y - pad) / rd.Unit()
	if y >= n.Y+pad && i < len(pv.f.places[pv.cat]) {
		return i
	}

	return -1
}

// fbPlacesHot is the hovered row, -1 once the list changed under it.
func fbPlacesHot(n *kit.Node) int {
	pv := fbPlacesOf(n)
	places := pv.f.places[pv.cat]
	if n.Hot < 0 || n.Hot >= len(places) || places[n.Hot].Path != n.Desc {
		return -1
	}

	return n.Hot
}

// Draw paints the places in panel order with their icons and labels.
func (w *Fsmenu) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	pv := fbPlacesOf(n)
	places := pv.f.places[pv.cat]
	u := rd.Unit()
	pad := fbPlacesPadPx(rd)
	r := kit.NodeRect(n)
	box := rd.Theme.Box
	rd.WidgetBox(&box, r, kit.CnrAll, nil)

	for i, pl := range places {
		row := kit.R(n.X+pad, n.Y+pad+i*u, n.W-2*pad, u)
		active := pl.Path == pv.f.dir // the current folder
		st := 0
		if active {
			st |= kit.STSelect
		}
		if i == fbPlacesHot(n) && n.Hovered() {
			st |= kit.STHover
		}
		w := kit.WidgetState(&rd.Theme.ListItem, st&kit.STSelect)
		rd.WidgetListItemBut(&w, row, st)
		col := rd.Theme.ListItem.Text
		if active {
			col = rd.Theme.ListItem.TextSel
		}
		rd.TextIcon(row, pl.Label, pl.Icon, col, kit.AlignLeft, true)
	}
}

// PointerMove updates the hovered row and its path tooltip.
func (w *Fsmenu) PointerMove(e *kit.InputEvent) int {
	n := w.BaseWidget()
	i := fbPlacesRowAt(n, e.Y)
	if i != n.Hot || fbPlacesHot(n) != i {
		n.Hot = i
		if i >= 0 {
			n.Desc = fbPlacesOf(n).f.places[fbPlacesOf(n).cat][i].Path // tooltip
		} else {
			n.Desc = ""
		}
		kit.Invalidate(n)
	}

	return 0
}

// Leave clears the row highlight.
func (w *Fsmenu) Leave() int {
	n := w.BaseWidget()
	n.Hot = -1
	kit.Invalidate(n)

	return 0
}

// Press navigates to the place under the pointer.
func (w *Fsmenu) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()
	pv := fbPlacesOf(n)
	i := fbPlacesRowAt(n, e.Y)
	if i < 0 {
		return 0
	}
	fbNavigate(pv.f, pv.f.places[pv.cat][i].Path, true)

	return 1
}

// Key is file.bookmark_delete / file.reset_recent on the hovered
// row: Delete or X.
func (w *Fsmenu) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()
	pv := fbPlacesOf(n)
	removable := pv.cat == FBCatBookmarks || pv.cat == FBCatRecent
	hot := fbPlacesHot(n)
	if !removable || hot < 0 ||
		!kit.KeysymIs(e.Keysym, "Delete") && !kit.KeysymIs(e.Keysym, "x") {
		return 0 // bubbles up to the browser's keymap
	}
	fbPlaceRemove(pv.f, pv.cat, hot)
	n.Hot = -1
	fbSaveBookmarks(pv.f)
	kit.Relayout(n)
	kit.Invalidate(n)

	return 1
}

// fbPlacesViewNew creates one list per category, in the panels' bodies.
func fbPlacesViewNew(f *fileBrowser, cat FBCategory, parent *kit.Node) *kit.Node {
	w := &Fsmenu{view: fbPlacesView{f: f, cat: cat}}
	n := kit.InitBase(w)
	n.Hot = -1
	parent.Add(n)

	return n
}
