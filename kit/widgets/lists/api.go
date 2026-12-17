// SPDX-License-Identifier: GPL-3.0-or-later

package lists

import "github.com/emad-elsaid/bui-go/kit"

// NewList creates a List widget.
func NewList() *List {
	w := &List{}
	w.RenameRow = -1
	kit.InitBase(w, &w.HoverIndex, &w.RowCount, &w.VerticalScroll, &w.IconItems, &w.ChoiceItems, &w.ItemIndex)

	return w
}

// NewTree creates a Tree widget.
func NewTree() *Tree {
	w := &Tree{data: treeData{guides: true}}
	kit.InitBase(w, &w.HoverIndex, &w.RowCount, &w.VerticalScroll, &w.IconItems)
	w.RenameRow = -1
	w.Rows = 8

	return w
}

// NewEmptyGridView creates a Gridview widget.
func NewEmptyGridView() *Gridview {
	w := &Gridview{}
	kit.InitBase(w, &w.HoverIndex, &w.ChoiceItems, &w.VerticalScroll, &w.ItemIndex, &w.IconItems)
	w.Tile = 4
	w.HeightUnits = 2

	return w
}
