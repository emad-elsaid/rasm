// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import "github.com/emad-elsaid/bui-go/kit"

// NewFilebrowser creates a Filebrowser widget with its owned child widgets.
func NewFilebrowser() *Filebrowser {
	w := &Filebrowser{}
	n := kit.InitBase(w)
	f := &fileBrowser{self: n, active: -1, anchor: -1}
	w.state = f

	fbBuildHeader(f)
	fbBuildSide(f)
	f.list = kit.InitBase(&Filelist{state: f, RenameRow: -1})
	n.Add(f.list)
	fbBuildExec(f)

	fbPlacesRead(f)
	fbNavigate(f, ".", false)

	return w
}

// NewFilelist creates a standalone Filelist widget with independent state.
func NewFilelist() *Filelist {
	w := &Filelist{RenameRow: -1}
	n := kit.InitBase(w)
	w.state = &fileBrowser{list: n, active: -1, anchor: -1}

	return w
}

// NewFsmenu creates a standalone Fsmenu widget with independent state.
func NewFsmenu() *Fsmenu {
	w := &Fsmenu{view: fbPlacesView{f: &fileBrowser{active: -1, anchor: -1}, cat: FBCatBookmarks}}
	kit.InitBase(w)

	return w
}
