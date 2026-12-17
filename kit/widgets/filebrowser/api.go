// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import "github.com/emad-elsaid/bui-go/kit"

// NewEmptyFileBrowser creates a Filebrowser widget with its owned child widgets.
func NewEmptyFileBrowser() *Filebrowser {
	w := &Filebrowser{}
	kit.InitBase(w)
	f := &fileBrowser{self: w, active: -1, anchor: -1}
	w.state = f

	fbBuildHeader(f)
	fbBuildSide(f)
	f.list = &Filelist{state: f, RenameRow: -1}
	kit.InitBase(f.list, &f.list.HoverIndex, &f.list.VerticalScroll)
	w.Add(f.list)
	fbBuildExec(f)

	fbPlacesRead(f)
	fbNavigate(f, ".", false)

	return w
}

// NewFilelist creates a standalone Filelist widget with independent state.
func NewFilelist() *Filelist {
	w := &Filelist{RenameRow: -1}
	kit.InitBase(w, &w.HoverIndex, &w.VerticalScroll)
	w.state = &fileBrowser{list: w, active: -1, anchor: -1}

	return w
}

// NewFsmenu creates a standalone Fsmenu widget with independent state.
func NewFsmenu() *Fsmenu {
	w := &Fsmenu{view: fbPlacesView{f: &fileBrowser{active: -1, anchor: -1}, cat: FBCatBookmarks}}
	kit.InitBase(w, &w.HoverIndex)

	return w
}
