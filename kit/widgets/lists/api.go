// SPDX-License-Identifier: GPL-3.0-or-later

package lists

import "github.com/emad-elsaid/bui-go/kit"

// NewList creates a List widget.
func NewList() *List {
	w := &List{rowView: rowView{RenameRow: -1}}
	kit.InitBase(w)
	w.Flags |= kit.NFHasMin | kit.NFInteger
	w.Vmin = 0
	return w
}

// NewTree creates a Tree widget.
func NewTree() *Tree {
	w := &Tree{
		rowView: rowView{RenameRow: -1},
		data:    treeData{guides: true},
	}
	n := kit.InitBase(w)
	n.Rows = 8
	return w
}

// NewGridview creates a Gridview widget.
func NewGridview() *Gridview {
	w := &Gridview{}
	n := kit.InitBase(w)
	w.Tile = 4
	n.HeightUnits = 2
	n.Flags |= kit.NFHasMin | kit.NFInteger
	return w
}
