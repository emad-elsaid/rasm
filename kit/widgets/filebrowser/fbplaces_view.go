// The tools-region place list (template_list over FILEBROWSER_UL_dir).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import "github.com/emad-elsaid/bui-go/kit"

type fbPlacesView struct {
	f   *fileBrowser
	cat FBCategory
}

func fbPlacesOf(n *kit.Node) *fbPlacesView { return n.Ext.(*fbPlacesView) }

func fbPlacesPadPx() int { return int(fbPlacesPad * float32(kit.Unit())) }

func fbPlacesMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	pv := fbPlacesOf(n)
	rows := max(1, len(pv.f.places[pv.cat]))
	return 6 * kit.Unit(), rows*kit.Unit() + 2*fbPlacesPadPx()
}

func fbPlacesRowAt(n *kit.Node, y int) int {
	pv := fbPlacesOf(n)
	pad := fbPlacesPadPx()
	i := (y - n.Y - pad) / kit.Unit()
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

func fbPlacesDraw(rd *kit.Renderer, n *kit.Node) {
	pv := fbPlacesOf(n)
	places := pv.f.places[pv.cat]
	r := kit.NodeRect(n)
	box := rd.Theme.Box
	rd.WidgetBox(&box, r, kit.CnrAll, nil)
	for i, pl := range places {
		row := kit.R(n.X+fbPlacesPadPx(), n.Y+fbPlacesPadPx()+i*kit.Unit(), n.W-2*fbPlacesPadPx(), kit.Unit())
		active := pl.Path == pv.f.dir // the current folder
		st := 0
		if active {
			st |= kit.STSelect
		}
		if i == fbPlacesHot(n) && n.Hovered() {
			st |= kit.STHover
		}
		var w kit.WCol
		kit.WidgetState(&w, &rd.Theme.ListItem, st&kit.STSelect)
		rd.WidgetListItemBut(&w, row, st)
		col := rd.Theme.ListItem.Text
		if active {
			col = rd.Theme.ListItem.TextSel
		}
		rd.TextIcon(row, pl.Label, pl.Icon, col, kit.AlignLeft, true)
	}
}

func fbPlacesMove(n *kit.Node, e *kit.InputEvent) int {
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

func fbPlacesLeave(n *kit.Node) int {
	n.Hot = -1
	kit.Invalidate(n)
	return 0
}

func fbPlacesPress(n *kit.Node, e *kit.InputEvent) int {
	pv := fbPlacesOf(n)
	i := fbPlacesRowAt(n, e.Y)
	if i < 0 {
		return 0
	}
	fbNavigate(pv.f, pv.f.places[pv.cat][i].Path, true)
	return 1
}

// fbPlacesKey is file.bookmark_delete / file.reset_recent on the hovered
// row: Delete or X.
func fbPlacesKey(n *kit.Node, e *kit.InputEvent) int {
	pv := fbPlacesOf(n)
	removable := pv.cat == FBCatBookmarks || pv.cat == FBCatRecent
	hot := fbPlacesHot(n)
	if !removable || hot < 0 ||
		!(kit.KeysymIs(e.Keysym, "Delete") || kit.KeysymIs(e.Keysym, "x")) {
		return 0 // bubbles up to the browser's keymap
	}
	fbPlaceRemove(pv.f, pv.cat, hot)
	n.Hot = -1
	fbSaveBookmarks(pv.f)
	kit.Relayout(n)
	kit.Invalidate(n)
	return 1
}

// fbPlacesBehaviour is the tools-region place list class.
type fbPlacesBehaviour struct{}

func (fbPlacesBehaviour) ClassName() string { return "fsmenu" }
func (fbPlacesBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return fbPlacesMeasure(rd, n)
}
func (fbPlacesBehaviour) Draw(rd *kit.Renderer, n *kit.Node)       { fbPlacesDraw(rd, n) }
func (fbPlacesBehaviour) Press(n *kit.Node, e *kit.InputEvent) int { return fbPlacesPress(n, e) }
func (fbPlacesBehaviour) Move(n *kit.Node, e *kit.InputEvent) int  { return fbPlacesMove(n, e) }
func (fbPlacesBehaviour) Leave(n *kit.Node) int                    { return fbPlacesLeave(n) }
func (fbPlacesBehaviour) Key(n *kit.Node, e *kit.InputEvent) int   { return fbPlacesKey(n, e) }

var fbPlacesClass = kit.NewClass(fbPlacesBehaviour{}, kit.ClassMeta{Name: "fsmenu", Flags: kit.ClsInteractive})

// fbPlacesViewNew creates one list per category, in the panels' bodies.
func fbPlacesViewNew(f *fileBrowser, cat FBCategory, parent *kit.Node) *kit.Node {
	n := kit.NewNodeOfClass(fbPlacesClass)
	n.Ext = &fbPlacesView{f: f, cat: cat}
	n.Hot = -1
	parent.Add(n)
	return n
}
