// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/internal/filemodel"
)

// SetDir expands a leading tilde and navigates only when the directory changes.
func (w *Filebrowser) SetDir(path string) {
	path = expandUser(path)
	if strings.TrimSuffix(path, "/") == strings.TrimSuffix(w.Dir(), "/") {
		return
	}

	rasm.Stale(w)
	filemodel.Navigate(w.state, path, false)
	w.Relayout()
	w.Invalidate()
}

// Dir returns the current directory with its trailing separator.
func (w *Filebrowser) Dir() string {
	return w.state.Dir
}

// SetFile accepts a filename or a path whose parent becomes the current directory.
func (w *Filebrowser) SetFile(name string) {
	rasm.Stale(w)
	filemodel.ApplyFile(w.state, name)
	w.Relayout()
	w.Invalidate()
}

// File returns the filename entered in the browser.
func (w *Filebrowser) File() string {
	if field := w.state.Fname; field != nil {
		return field.Text
	}

	return ""
}

// SetButton changes the execute button label.
func (w *Filebrowser) SetButton(text string) {
	rasm.Stale(w)

	w.state.ExecLabel = text
	filemodel.UpdateExec(w.state)
	w.Relayout()
	w.Invalidate()
}

// SetSearch updates the search field and filters the listing.
func (w *Filebrowser) SetSearch(query string) {
	rasm.Stale(w)

	if field := w.state.SearchF; field != nil {
		field.SetTextValue(query)
		filemodel.SearchSet(w.state, query)
		rasm.Invalidate(field)
	}

	w.Relayout()
	w.Invalidate()
}

// Search returns the current search query.
func (w *Filebrowser) Search() string {
	return w.state.Search
}

// SetBookmarksFile reads bookmarks from path.
func (w *Filebrowser) SetBookmarksFile(path string) {
	rasm.Stale(w)

	w.state.BookmarksPath = path
	_ = filemodel.ReadBookmarks(w.state)
	w.Relayout()
	w.Invalidate()
}

// BookmarksFile returns the configured bookmarks path.
func (w *Filebrowser) BookmarksFile() string {
	return w.state.BookmarksPath
}

// SetFilters replaces the extension filters and reapplies them to the listing.
func (w *Filebrowser) SetFilters(filters []string) {
	rasm.Stale(w)
	filemodel.FiltersSet(w.state, filters)
	filemodel.FilterSort(w.state)
	w.Relayout()
	w.Invalidate()
}

// SetFilter selects the nearest available filter index.
func (w *Filebrowser) SetFilter(index int) {
	rasm.Stale(w)

	f := w.state
	if f.FilterDD != nil {
		f.FilterDD.Value = float64(rasm.ClampI(index, 0, max(0, len(f.Filters)-1)))
		rasm.Invalidate(f.FilterDD)
	}

	filemodel.FilterSort(f)
}

// Filter returns the active filter index.
func (w *Filebrowser) Filter() int {
	return filemodel.FilterIndex(w.state)
}

// SetShowHidden controls whether hidden entries appear in the listing.
func (w *Filebrowser) SetShowHidden(show bool) {
	rasm.Stale(w)

	if button := w.state.BHidden; button != nil {
		button.Value = rasm.Btof(show)
		rasm.Invalidate(button)
	}

	filemodel.FilterSort(w.state)
}

// ShowHidden reports whether hidden entries are shown.
func (w *Filebrowser) ShowHidden() bool {
	return filemodel.ShowHidden(w.state)
}

// SetSort orders entries by name, modification time or size.
func (w *Filebrowser) SetSort(order FBSort) {
	rasm.Stale(w)

	w.state.Sort = min(max(order, FBSortAlpha), FBSortSize)
	filemodel.FilterSort(w.state)
}

// Sort returns the active sort column.
func (w *Filebrowser) Sort() FBSort {
	return w.state.Sort
}

// SetInvert switches between normal and reversed sorting.
func (w *Filebrowser) SetInvert(on bool) {
	rasm.Stale(w)

	w.state.Invert = on
	filemodel.FilterSort(w.state)
}

// Invert reports whether the sorting order is reversed.
func (w *Filebrowser) Invert() bool {
	return w.state.Invert
}

// SetMode updates the listing and action button for the requested dialog mode.
func (w *Filebrowser) SetMode(mode FBMode) {
	rasm.Stale(w)

	f := w.state

	f.Mode = min(max(mode, FBModeOpen), FBModeDirectory)
	filemodel.UpdateExec(f)
	w.Relayout()
	filemodel.FilterSort(f)
}

// Mode returns the active dialog mode.
func (w *Filebrowser) Mode() FBMode {
	return w.state.Mode
}

// SetMultiple controls whether multiple files can be selected.
func (w *Filebrowser) SetMultiple(on bool) {
	rasm.Stale(w)

	w.state.Multiple = on
}

// Multiple reports whether multiple files can be selected.
func (w *Filebrowser) Multiple() bool {
	return w.state.Multiple
}

// SetState updates the dialog state without submitting or cancelling it.
func (w *Filebrowser) SetState(state FBState) {
	rasm.Stale(w)

	w.state.State = min(max(state, FBStateCancelled), FBStateChosen)
}

// State reports whether the user is browsing, has chosen paths or has cancelled.
func (w *Filebrowser) State() FBState {
	return w.state.State
}

// Refresh rescans the current directory.
func (w *Filebrowser) Refresh() {
	rasm.Stale(w)
	filemodel.Reload(w.state)
}

// Execute submits the current selection.
func (w *Filebrowser) Execute() {
	rasm.Stale(w)
	filemodel.Submit(w.state)
}

// CancelDialog closes the dialog without accepting paths.
func (w *Filebrowser) CancelDialog() {
	rasm.Stale(w)
	filemodel.Finish(w.state, FBStateCancelled)
}

// Path returns the first chosen path or an empty string.
func (w *Filebrowser) Path() string {
	if len(w.state.Result) == 0 {
		return ""
	}

	return w.state.Result[0]
}

// Result returns the chosen paths without copying them.
func (w *Filebrowser) Result() []string {
	return w.state.Result
}

// SelectedCount counts selected entries.
func (w *Filebrowser) SelectedCount() int {
	count, _ := filemodel.CountSelected(w.state, false)

	return count
}

// Count returns the visible entry count, including the parent directory.
func (w *Filebrowser) Count() int {
	return w.state.Nvis
}

// DialogSize returns the preferred dialog width and height in pixels.
func (w *Filebrowser) DialogSize() (int, int) {
	unit := rasm.RendererOf(w).Unit()

	return fbDialogW * unit, fbDialogH * unit
}

// List returns the browser's file listing.
func (w *Filebrowser) List() *filelist.Filelist {
	return w.list
}
