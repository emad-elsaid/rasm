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

// ListLink initializes an independent listing with no selection.
func ListLink(list Listing) Link {
	return Link{browser: &Browser{List: list, Active: -1, Anchor: -1}}
}

// BookmarksLink initializes an independent bookmarks menu.
func BookmarksLink() Link {
	return Link{browser: &Browser{Active: -1, Anchor: -1}, category: FBCatBookmarks}
}

// PlacesLink connects a sidebar to a category in its owning browser.
func PlacesLink(f *Browser, category FBCategory) Link {
	return Link{browser: f, category: category}
}

// FileLink returns a snapshot of the view's binding.
func (l Link) FileLink() Link {
	return l
}

// Of returns the model shared by the linked views.
func Of(l Link) *Browser {
	return l.browser
}

// Places returns the browser and category shown by a sidebar.
func Places(l Link) (*Browser, FBCategory) {
	return l.browser, l.category
}

func (f *Browser) reveal(i int) {
	if f.List != nil {
		f.List.Reveal(i)
	}
}
