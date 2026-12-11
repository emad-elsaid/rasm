// The tools-region place list (template_list over FILEBROWSER_UL_dir).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

type fbPlacesView struct {
	f   *fileBrowser
	cat FBCategory
}

func fbPlacesOf(n *Node) *fbPlacesView { return n.Ext.(*fbPlacesView) }

func fbPlacesPadPx() int { return int(fbPlacesPad * float32(Unit())) }

func (rd *Renderer) fbPlacesMeasure(n *Node) (int, int) {
	pv := fbPlacesOf(n)
	rows := max(1, len(pv.f.places[pv.cat]))
	return 6 * Unit(), rows*Unit() + 2*fbPlacesPadPx()
}

func fbPlacesRowAt(n *Node, y int) int {
	pv := fbPlacesOf(n)
	pad := fbPlacesPadPx()
	i := (y - n.Y - pad) / Unit()
	if y >= n.Y+pad && i < len(pv.f.places[pv.cat]) {
		return i
	}
	return -1
}

// fbPlacesHot is the hovered row, -1 once the list changed under it.
func fbPlacesHot(n *Node) int {
	pv := fbPlacesOf(n)
	places := pv.f.places[pv.cat]
	if n.Hot < 0 || n.Hot >= len(places) || places[n.Hot].Path != n.Desc {
		return -1
	}
	return n.Hot
}

func (rd *Renderer) fbPlacesDraw(n *Node) {
	pv := fbPlacesOf(n)
	places := pv.f.places[pv.cat]
	r := NodeRect(n)
	box := rd.Theme.Box
	rd.WidgetBox(&box, r, CnrAll, nil)
	for i, pl := range places {
		row := R(n.X+fbPlacesPadPx(), n.Y+fbPlacesPadPx()+i*Unit(), n.W-2*fbPlacesPadPx(), Unit())
		active := pl.Path == pv.f.dir // the current folder
		st := 0
		if active {
			st |= STSelect
		}
		if i == fbPlacesHot(n) && n.Hovered() {
			st |= STHover
		}
		var w WCol
		WidgetState(&w, &rd.Theme.ListItem, st&STSelect)
		rd.WidgetListItemBut(&w, row, st)
		col := rd.Theme.ListItem.Text
		if active {
			col = rd.Theme.ListItem.TextSel
		}
		rd.TextIcon(row, pl.Label, pl.Icon, col, AlignLeft, true)
	}
}

func fbPlacesMove(n *Node, e *InputEvent) int {
	i := fbPlacesRowAt(n, e.Y)
	if i != n.Hot || fbPlacesHot(n) != i {
		n.Hot = i
		if i >= 0 {
			n.Desc = fbPlacesOf(n).f.places[fbPlacesOf(n).cat][i].Path // tooltip
		} else {
			n.Desc = ""
		}
		Invalidate(n)
	}
	return 0
}

func fbPlacesLeave(n *Node) int {
	n.Hot = -1
	Invalidate(n)
	return 0
}

func fbPlacesPress(n *Node, e *InputEvent) int {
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
func fbPlacesKey(n *Node, e *InputEvent) int {
	pv := fbPlacesOf(n)
	removable := pv.cat == FBCatBookmarks || pv.cat == FBCatRecent
	hot := fbPlacesHot(n)
	if !removable || hot < 0 ||
		!(KeysymIs(e.Keysym, "Delete") || KeysymIs(e.Keysym, "x")) {
		return 0 // bubbles up to the browser's keymap
	}
	fbPlaceRemove(pv.f, pv.cat, hot)
	n.Hot = -1
	fbSaveBookmarks(pv.f)
	Relayout(n)
	Invalidate(n)
	return 1
}

// fbPlacesBehaviour is the tools-region place list class.
type fbPlacesBehaviour struct{}

func (fbPlacesBehaviour) ClassName() string { return "fsmenu" }
func (fbPlacesBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.fbPlacesMeasure(n)
}
func (fbPlacesBehaviour) Draw(rd *Renderer, n *Node)       { rd.fbPlacesDraw(n) }
func (fbPlacesBehaviour) Press(n *Node, e *InputEvent) int { return fbPlacesPress(n, e) }
func (fbPlacesBehaviour) Move(n *Node, e *InputEvent) int  { return fbPlacesMove(n, e) }
func (fbPlacesBehaviour) Leave(n *Node) int                { return fbPlacesLeave(n) }
func (fbPlacesBehaviour) Key(n *Node, e *InputEvent) int   { return fbPlacesKey(n, e) }

var fbPlacesClass = NewClass(fbPlacesBehaviour{}, ClassMeta{Name: "fsmenu", Flags: ClsInteractive})

// fbPlacesViewNew creates one list per category, in the panels' bodies.
func fbPlacesViewNew(f *fileBrowser, cat FBCategory, parent *Node) *Node {
	n := NewNodeOfClass(fbPlacesClass)
	n.Ext = &fbPlacesView{f: f, cat: cat}
	n.Hot = -1
	parent.Add(n)
	return n
}
