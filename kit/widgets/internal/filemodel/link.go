// SPDX-License-Identifier: GPL-3.0-or-later

// Package filemodel shares directory data and file operations between browser views.
package filemodel

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Listing controls the visible rows and inline editing of a file list.
type Listing interface {
	kit.Widget
	View(axis int) (first, visible, total int)
	Reveal(int)
	ResetView()
	BeginRename(int, string)
}

// Link connects a file list or places menu to its browser.
type Link struct {
	browser  *Browser
	category FBCategory
}

type linked interface {
	link() *Link
}

func (l *Link) link() *Link {
	return l
}

// ListLink initializes an independent listing with no selection.
func ListLink(list Listing) Link {
	return Link{browser: &Browser{List: list, Active: -1, Anchor: -1}}
}

// BookmarksLink initializes an independent bookmarks menu.
func BookmarksLink() Link {
	return Link{browser: &Browser{Active: -1, Anchor: -1}, category: FBCatBookmarks}
}

// BindPlaces connects a sidebar to a category in its owning browser.
func BindPlaces(menu linked, f *Browser, category FBCategory) {
	*menu.link() = Link{browser: f, category: category}
}

// Of returns the model shared by the linked views.
func Of(view linked) *Browser {
	return view.link().browser
}

// Places returns the browser and category shown by a sidebar.
func Places(menu linked) (*Browser, FBCategory) {
	l := menu.link()

	return l.browser, l.category
}

func (f *Browser) reveal(i int) {
	if f.List != nil {
		f.List.Reveal(i)
	}
}
