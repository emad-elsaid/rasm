// SPDX-License-Identifier: GPL-3.0-or-later

// Package filebrowser provides a directory browser with file selection controls.
package filebrowser

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/fsmenu"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Filebrowser combines directory navigation, file selection and dialog controls.
type Filebrowser struct {
	rasm.Base

	Directory, Filename       string
	InitialMode               FBMode
	MultiSelect               bool
	HistoryLimit, RecentLimit int
	Filters                   []string
	Button                    string
	OnChange                  func(directory string)
	OnSubmit                  func(paths []string) // Empty paths indicate cancellation.
	state                     *dialog
}

// FBMode selects which paths the browser accepts.
type FBMode int

// FBState tracks whether the user is browsing, has chosen paths or has cancelled.
type FBState int

type dialog struct {
	*filelist.Browser

	Self   *Filebrowser
	Mode   FBMode
	State  FBState
	Result []string

	// Dialog controls.
	BPrev, BNext, BParent, BRefresh, BNewDir button.Button
	Path                                     textfield.TextField
	SearchF                                  search.Search
	BHidden                                  toggle.Toggle
	Side                                     column.Column
	listing                                  filelist.Filelist
	Fname                                    textfield.TextField
	FilterDD                                 dropdown.Dropdown
	BCancel, BExec                           button.Button

	// region rects, screen space
	RSide, RHeader, RExec rasm.Rect
}

const (
	fbNaturalW       = 30
	fbNaturalH       = 18
	fbSideW          = 10
	fbSideWNarrow    = 7
	fbSideAreaWide   = 24
	fbSideAreaNarrow = 16
	fbCompactBar     = 17
	fbBarScale       = 1.3
	fbMargin         = 0.4
	fbSpace          = 0.25
	fbButtonMinW     = 4
	fbFilterMinW     = 5
	fbSearchMinW     = 4
	fbSearchMaxW     = 8
)

const (
	// FBModeOpen selects existing files.
	FBModeOpen FBMode = iota
	// FBModeSave accepts a new filename or confirms an overwrite.
	FBModeSave
	// FBModeDirectory selects a folder.
	FBModeDirectory
)

const (
	// FBStateCancelled marks cancellation without accepting paths.
	FBStateCancelled FBState = -1
	// FBStateBrowsing keeps the dialog open for input.
	FBStateBrowsing FBState = 0
	// FBStateChosen makes the result paths available to the caller.
	FBStateChosen FBState = 1
)

// Browse opens a file or directory picker for an attached path field.
func Browse(field *pathfield.PathField) {
	if field == nil || field.Ctx() == nil {
		return
	}

	ctx := field.Ctx()

	var value string

	mode := FBModeOpen

	if field.Directory {
		mode = FBModeDirectory
	}

	w := &Filebrowser{InitialMode: mode}

	w.OnSubmit = func(paths []string) {
		if field.Ctx() != ctx || len(paths) == 0 || field.Value() != value {
			return
		}

		if edit := field.Editor.ActiveEdit(); edit != nil && (edit.Text != value || edit.Ime.Composing) {
			return
		}

		field.SetValue(paths[0])
	}

	if w.Open(ctx) {
		value = field.Value()
	}
}

// Open presents a detached browser over the whole context until it is dismissed.
func (w *Filebrowser) Open(ctx *rasm.Context) bool {
	if w == nil || ctx == nil {
		return false
	}

	if ctx.Modal != nil || ctx.Layers.Modal() != nil || w.Ctx() != nil || w.Parent() != nil {
		return false
	}

	previous := ctx.Focus
	if !ctx.Layers.Mount(rasm.Layer{
		Widget: w, Position: rasm.AfterHeader, Input: rasm.LayerModal,
		OnDetach: func(*rasm.Base) {
			var result []string

			if w.state != nil && w.state.State == FBStateChosen {
				result = append(result, w.state.Result...)
			}

			if previous != nil && previous.Ctx() == ctx {
				if previous.Has(rasm.FlagTextInput) {
					ctx.FocusNode(previous)
				} else {
					ctx.TakeFocus(previous)
				}
			}

			if w.OnSubmit != nil {
				w.OnSubmit(result)
			}
		},
	}) {
		return false
	}

	if w.state.State != FBStateBrowsing {
		w.state.SelectNone()
	}

	w.state.State = FBStateBrowsing
	w.state.Result = nil

	ctx.Popups.CloseAll()
	ctx.DismissHover()

	if ctx.Layers.Modal() != &w.Base {
		return false
	}

	ctx.TakeFocus(&w.state.listing)

	return ctx.Layers.Modal() == &w.Base
}

// Init binds the filebrowser at its final address.
func (w *Filebrowser) Init() {
	if w.Widget() != nil {
		return
	}

	w.state = &dialog{Self: w}
	rasm.InitBase(w)

	f := w.state

	f.Browser = f.listing.Browser()
	f.HistoryLimit, f.Places().RecentLimit = w.HistoryLimit, w.RecentLimit

	fbBuildHeader(f)
	fbBuildSide(f)
	fbBuildExec(f)

	f.bind()

	w.SetMode(w.InitialMode)

	if w.MultiSelect {
		w.SetMultiple(true)
	}

	if len(w.Filters) > 0 {
		w.SetFilters(w.Filters)
	}

	parent, name := filepath.Split(w.Filename)
	if parent != "" {
		f.Navigate(expandUser(parent), false)
	}

	if f.Dir() == "" && w.Directory != "" {
		f.Navigate(expandUser(w.Directory), false)
	}

	if f.Dir() == "" {
		f.Navigate(".", false)
	}

	if name != "" {
		f.setFilename(name)
	}

	if err := f.Places().Load(); err != nil {
		f.Err = "Could not read bookmarks"
	}

	fbBindHandlers(w)
}

// ChildCount includes all permanent controls, even when hidden.
func (w *Filebrowser) ChildCount() int {
	if w.state == nil {
		return 0
	}

	return 14
}

// Child returns a header, sidebar, listing or action control in tree order.
func (w *Filebrowser) Child(i int) rasm.Widget {
	f := w.state
	if f == nil {
		return nil
	}

	switch i {
	case 0:
		return &f.BPrev
	case 1:
		return &f.BNext
	case 2:
		return &f.BParent
	case 3:
		return &f.BRefresh
	case 4:
		return &f.BNewDir
	case 5:
		return &f.Path
	case 6:
		return &f.SearchF
	case 7:
		return &f.BHidden
	case 8:
		return &f.Side
	case 9:
		return &f.listing
	case 10:
		return &f.Fname
	case 11:
		return &f.FilterDD
	case 12:
		return &f.BCancel
	case 13:
		return &f.BExec
	}

	return nil
}

func fbBindHandlers(widget *Filebrowser) {
	rasm.On(widget, rasm.Handlers{
		Change: func(rasm.Widget) {
			if widget.OnChange != nil {
				widget.OnChange(widget.Dir())
			}
		},
		Submit: func(_ rasm.Widget, accepted, _ float64) {
			if ctx := widget.Ctx(); ctx != nil && ctx.Layers.Modal() == &widget.Base {
				ctx.Layers.Remove(widget)

				return
			}

			if widget.OnSubmit == nil {
				return
			}

			paths := []string{}
			if accepted > 0 {
				paths = append(paths, widget.Result()...)
			}

			widget.OnSubmit(paths)
		},
	})
}

// Metadata exposes the browser as an interactive group.
func (w *Filebrowser) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "filebrowser", A11yRole: a11y.RoleGroup, Flags: rasm.FlagInteractive}
}

func fbButton(b *button.Button, icon icons.Icon, tip string, cb func()) {
	b.Icon = icon
	b.InvalidateContent()

	b.Tooltip = tooltip.Text(tip)
	b.OnClick = cb
}

func fbBuildHeader(f *dialog) {
	fbButton(&f.BPrev, icons.Back(), "Move to previous folder", f.GoBack)
	fbButton(&f.BNext, icons.Forward(), "Move to next folder", f.GoForward)
	fbButton(&f.BParent, icons.FileParent(), "Move to parent directory", f.GoParent)
	fbButton(&f.BRefresh, icons.FileRefresh(), "Refresh the file list", f.Reload)
	fbButton(&f.BNewDir, icons.Newfolder(), "Create a new folder", f.CreateFolder)

	f.Path.Tooltip = tooltip.Text("Directory path")
	f.Path.BeforeChange = func() { f.Navigate(f.Path.Text, true) }

	f.SearchF.Placeholder = "Filter"
	f.SearchF.BeforeChange = func() { f.SetSearch(f.SearchF.TextValue()) }

	f.BHidden.Tooltip = tooltip.Text("Show hidden dot files (Ctrl+H)")
	f.BHidden.BeforeChange = func() {
		f.SetShowHidden(f.BHidden.Value != 0)
	}
	f.BHidden.Icon = icons.HideOn()
	f.BHidden.IconOn = icons.HideOff()
}

func fbBuildSide(f *dialog) {
	f.Side.SetPaddingUnits(fbMargin)
	f.Side.SetSpacingUnits(0.2)

	for c, title := range [filelist.FBCatNum]string{"Volumes", "System", "Bookmarks", "Recent"} {
		places := rasm.Init(&fsmenu.Fsmenu{})
		places.BindBrowser(f.Browser, filelist.FBCategory(c))

		f.Side.Add(rasm.Init(&panel.Panel{Title: text.Text{String: title}, Content: []rasm.Widget{places}}))
	}
}

func fbBuildExec(f *dialog) {
	f.Fname.Tooltip = tooltip.Text("File name")
	f.Fname.BeforeChange = func() {
		// Entering a folder name or path navigates there.
		if f.Fname.Text != "" {
			p := filelist.PathResolve(f.Dir(), f.Fname.Text)
			if filelist.PathIsDir(p) {
				f.Fname.Text = ""
				f.Navigate(p, true)

				return
			}
		}

		f.UpdateExec()
	}

	f.FilterDD.BeforeChange = func() {
		f.SetFilter(int(f.FilterDD.Value))
	}

	f.BCancel.String = "Cancel"
	f.BExec.SetActiveDefault(true)
}

// Destroy releases directory entries, places and dialog state.
func (w *Filebrowser) Destroy() {
	f := w.state

	f.OnNavigate, f.OnSelect, f.OnSubmit, f.OnCancel, f.OnHidden, f.FieldText = nil, nil, nil, nil, nil, nil
	f.EntriesFree()
	f.Places().Clear()
	f.HistoryFree()

	f.List = nil
	f.Result = nil
	w.state = nil
}

// -- layout and drawing ------------------------------------------------

// fbArrangeShown shows or hides a part from arrange (no relayout request).
func fbArrangeShown(rd *rasm.Renderer, widget rasm.Widget, on bool, x, y, w, h float32) {
	c := widget.BaseWidget()
	if on {
		c.SetLayoutVisible(true)
	} else {
		c.SetLayoutVisible(false)
	}

	if on {
		rasm.Arrange(c, x, y, w, h, rd)
	} else {
		rasm.Arrange(c, x, y, 0, 0, rd)
	}
}

func barContent(rd *rasm.Renderer, r rasm.Rect) rasm.Rect {
	margin := fbMargin * rd.LayoutUnit()

	return rasm.R(r.Xmin+margin, r.Ymin+margin, r.W()-2*margin, r.H()-2*margin)
}

func fbArrangeHeader(rd *rasm.Renderer, f *dialog, x, y, w float32) {
	u := rd.LayoutUnit()
	iconSize := fbBarScale * u
	size := max(iconSize, rd.RowHeight())

	f.RHeader = rasm.R(x, y, w, size+2*fbMargin*u)

	r := barContent(rd, f.RHeader)

	if w < fbCompactBar*u {
		f.RHeader.Ymax += iconSize + fbSpace*u

		top := rasm.R(r.Xmin, r.Ymin, r.W(), iconSize)

		compact := flex.Item{
			Basis: min(iconSize, top.W()/6), MinHeight: iconSize, MaxHeight: iconSize, AlignSelf: flex.Center,
		}
		flex.Arrange(rd, top, flex.Layouter{Align: true, DefaultItem: compact}, visibleControls(
			&f.BPrev.Base, &f.BNext.Base, &f.BParent.Base, &f.BRefresh.Base, &f.BNewDir.Base, &f.BHidden.Base)...)

		bottom := rasm.R(r.Xmin, r.Ymin+iconSize+fbSpace*u, r.W(), size)

		flex.Arrange(rd, bottom, flex.Layouter{GapUnits: fbSpace, DefaultItem: flex.Portion(1)},
			visibleControls(&f.Path.Base, &f.SearchF.Base)...)

		return
	}

	square := flex.Item{Basis: iconSize, MinHeight: iconSize, MaxHeight: iconSize, AlignSelf: flex.Center}
	nav := visibleControls(&f.BPrev.Base, &f.BNext.Base, &f.BParent.Base, &f.BRefresh.Base)
	flex.Arrange(rd, r, flex.Layouter{Align: true, DefaultItem: square}, nav...)

	for _, child := range nav {
		if child != nil {
			r.Xmin = child.LayoutRect.Xmax + fbSpace*u
		}
	}

	searchW := min(fbSearchMaxW*u, max(fbSearchMinW*u, w/5))
	trailing := visibleControls(&f.SearchF.Base, &f.BHidden.Base)
	flex.Arrange(rd, r, flex.Layouter{
		GapUnits: fbSpace, Justify: flex.End, Items: []flex.Item{{Basis: searchW}, square},
	}, trailing...)

	for _, child := range trailing {
		if child != nil {
			r.Xmax = child.LayoutRect.Xmin - fbSpace*u

			break
		}
	}

	path := flex.Portion(1)

	path.MinWidth = 2 * u
	flex.Arrange(
		rd,
		r,
		flex.Layouter{GapUnits: fbSpace, Items: []flex.Item{square, path}},
		visibleControls(&f.BNewDir.Base, &f.Path.Base)...,
	)
}

// fbArrangeExec places Cancel before the execution button.
func fbArrangeExec(rd *rasm.Renderer, f *dialog, x, y, w float32) {
	u := rd.LayoutUnit()
	size := max(fbBarScale*u, rd.RowHeight())

	f.RExec = rasm.R(x, y, w, size+2*fbMargin*u)

	r := barContent(rd, f.RExec)
	f.Fname.SetLayoutVisible(f.Mode != FBModeDirectory)
	f.FilterDD.SetLayoutVisible(len(f.FilterDD.Items) > 0)

	if w < fbCompactBar*u {
		if f.Fname.Visible() || f.FilterDD.Visible() {
			f.RExec.Ymin -= size + fbSpace*u
		}

		r = barContent(rd, f.RExec)

		top := rasm.R(r.Xmin, r.Ymin, r.W(), max(0, r.H()-size-fbSpace*u))
		bottom := rasm.R(r.Xmin, r.Ymax-size, r.W(), size)

		flex.Arrange(rd, top, flex.Layouter{GapUnits: fbSpace, DefaultItem: flex.Portion(1)},
			visibleControls(&f.Fname.Base, &f.FilterDD.Base)...)
		flex.Arrange(
			rd,
			bottom,
			flex.Layouter{GapUnits: fbSpace, DefaultItem: flex.Portion(1)},
			visibleControls(&f.BCancel.Base, &f.BExec.Base)...)

		return
	}

	buttonItem := flex.Item{MinWidth: fbButtonMinW * u}
	name := flex.Portion(1)

	name.MinWidth = 2 * u

	minW := fbFilterMinW * u
	filter := flex.Item{MinWidth: minW, MaxWidth: max(minW, w/3)}
	o := flex.Layouter{GapUnits: fbSpace, Justify: flex.End, Items: []flex.Item{name, filter, buttonItem, buttonItem}}
	flex.Arrange(rd, r, o, visibleControls(&f.Fname.Base, &f.FilterDD.Base, &f.BCancel.Base, &f.BExec.Base)...)
}

// Draw paints the region backgrounds outside the file list.
func (w *Filebrowser) Draw(rd *rasm.Renderer) {
	f := w.state
	header := colors.Over(rd.Theme.FileHeader, rd.Theme.FileBack)
	rd.Fill(f.RSide.Xmin, f.RSide.Ymin, f.RSide.W(), f.RSide.H(), rd.Theme.RegionBg)
	rd.Fill(f.RHeader.Xmin, f.RHeader.Ymin, f.RHeader.W(), f.RHeader.H(), header)
	rd.Fill(f.RExec.Xmin, f.RExec.Ymin, f.RExec.W(), f.RExec.H(), header)
}

// Layout returns the pixel size of a 30 by 18 UI unit browser.
func (w *Filebrowser) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	u := rd.LayoutUnit()

	return fbNaturalW * u, fbNaturalH * u
}

// Placed lays out the sidebar, listing and controls to fit the available width.
func (w *Filebrowser) Placed(rd *rasm.Renderer) {
	f := w.state
	u := rd.LayoutUnit()
	r := w.LayoutRect

	var sideW float32

	switch {
	case r.W() >= fbSideAreaWide*u:
		sideW = fbSideW * u
	case r.W() >= fbSideAreaNarrow*u:
		sideW = fbSideWNarrow * u
	}

	f.RSide = rasm.R(r.Xmin, r.Ymin, sideW, r.H())
	fbArrangeShown(rd, &f.Side, sideW > 0, r.Xmin, r.Ymin, sideW, r.H())

	mx, mw := r.Xmin+sideW, r.W()-sideW
	fbArrangeHeader(rd, f, mx, r.Ymin, mw)

	fbArrangeExec(rd, f, mx, r.Ymax-max(fbBarScale*u, rd.RowHeight())-2*fbMargin*u, mw)

	rasm.Arrange(&f.listing, mx, f.RHeader.Ymax, mw, max(0, f.RExec.Ymin-f.RHeader.Ymax), rd)
}

// -- the node ----------------------------------------------------------

// Key dispatches browser navigation and selection shortcuts.
func (w *Filebrowser) Key(e *input.Event) int {
	return w.state.Keymap(e)
}

// expandUser replaces a leading tilde with the user's home directory.
func expandUser(path string) string {
	if !strings.HasPrefix(path, "~") {
		return path
	}

	end := strings.IndexByte(path, '/')
	if end < 0 {
		end = len(path)
	}

	name := path[1:end]
	if name == "" { // "~" or "~/..."
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}

		if end == len(path) {
			return home
		}

		return filepath.Join(home, path[end+1:])
	}

	// Look up named users in /etc/passwd.
	if data, err := os.ReadFile("/etc/passwd"); err == nil {
		for line := range strings.SplitSeq(string(data), "\n") {
			f := strings.Split(line, ":")
			if len(f) >= 6 && f[0] == name {
				return filepath.Join(f[5], path[end:])
			}
		}
	}

	return path
}

// SetDir expands a leading tilde and navigates only when the directory changes.
func (w *Filebrowser) SetDir(path string) {
	path = expandUser(path)
	if strings.TrimSuffix(path, "/") == strings.TrimSuffix(w.Dir(), "/") {
		return
	}

	w.Stale()
	w.state.Navigate(path, false)
	w.Relayout()
	w.Invalidate()
}

// Dir returns the current directory with its trailing separator.
func (w *Filebrowser) Dir() string {
	return w.state.Dir()
}

// SetFile accepts a filename or a path whose parent becomes the current directory.
func (w *Filebrowser) SetFile(name string) {
	w.Stale()

	dir, file := filepath.Split(name)
	if dir != "" {
		w.state.Navigate(dir, false)
	}

	w.state.setFilename(file)
	w.Relayout()
	w.Invalidate()
}

// File returns the filename entered in the browser.
func (w *Filebrowser) File() string {
	return w.state.Fname.Text
}

// SetButton changes the execute label or restores the mode default for an empty label.
func (w *Filebrowser) SetButton(label string) {
	w.Button = label
	w.InvalidateContent()
}

// InvalidateContent applies direct Button edits while preserving overwrite confirmation.
func (w *Filebrowser) InvalidateContent() {
	if w.state != nil {
		w.state.UpdateExec()
	}
}

// SetSearch updates the search field and filters the listing.
func (w *Filebrowser) SetSearch(query string) {
	w.state.SearchF.SetTextValue(query)
	w.state.SetSearch(query)
	w.Relayout()
	w.Invalidate()
}

// Search returns the current search query.
func (w *Filebrowser) Search() string {
	return w.state.Search()
}

// SetBookmarksFile reads bookmarks from path.
func (w *Filebrowser) SetBookmarksFile(path string) {
	w.Stale()

	w.state.Places().BookmarksPath = path
	if err := w.state.Places().ReadBookmarks(); err != nil {
		w.state.Err = "Could not read bookmarks"
	}

	w.Relayout()
	w.Invalidate()
}

// BookmarksFile returns the configured bookmarks path.
func (w *Filebrowser) BookmarksFile() string {
	return w.state.Places().BookmarksPath
}

// SetFilters replaces the extension filters and reapplies them to the listing.
func (w *Filebrowser) SetFilters(filters []string) {
	w.Stale()
	w.state.FilterDD.SetItems(w.state.SetFilters(filters))

	w.state.FilterDD.Value = 0
	w.Relayout()
	w.Invalidate()
}

// SetFilter selects the nearest available filter index.
func (w *Filebrowser) SetFilter(index int) {
	w.Stale()

	f := w.state
	f.SetFilter(index)

	f.FilterDD.Value = float64(f.FilterIndex())
	f.FilterDD.Invalidate()
}

// Filter returns the active filter index.
func (w *Filebrowser) Filter() int {
	return w.state.FilterIndex()
}

// SetShowHidden controls whether hidden entries appear in the listing.
func (w *Filebrowser) SetShowHidden(show bool) {
	w.Stale()

	w.state.SetShowHidden(show)

	w.state.BHidden.Value = scalar.Btof(show)
	w.state.BHidden.Invalidate()
}

// ShowHidden reports whether hidden entries are shown.
func (w *Filebrowser) ShowHidden() bool {
	return w.state.ShowHidden()
}

// SetSort orders entries by name, modification time or size.
func (w *Filebrowser) SetSort(order filelist.FBSort) {
	w.Stale()

	w.state.SetSort(order)
}

// Sort returns the active sort column.
func (w *Filebrowser) Sort() filelist.FBSort {
	return w.state.Sort()
}

// SetInvert switches between normal and reversed sorting.
func (w *Filebrowser) SetInvert(on bool) {
	w.Stale()

	w.state.SetInvert(on)
}

// Invert reports whether the sorting order is reversed.
func (w *Filebrowser) Invert() bool {
	return w.state.Invert()
}

// SetMode updates the listing and action button for the requested dialog mode.
func (w *Filebrowser) SetMode(mode FBMode) {
	w.Stale()

	f := w.state

	f.Mode = scalar.Clamp(mode, FBModeOpen, FBModeDirectory)
	f.SetDirectoriesOnly(f.Mode == FBModeDirectory)
	f.UpdateExec()
	w.Relayout()
}

// Mode returns the active dialog mode.
func (w *Filebrowser) Mode() FBMode {
	return w.state.Mode
}

// SetMultiple controls whether multiple files can be selected.
func (w *Filebrowser) SetMultiple(on bool) {
	w.Stale()

	w.state.Multiple = on
}

// Multiple reports whether multiple files can be selected.
func (w *Filebrowser) Multiple() bool {
	return w.state.Multiple
}

// SetState updates the dialog state without submitting or cancelling it.
func (w *Filebrowser) SetState(state FBState) {
	w.Stale()

	w.state.State = scalar.Clamp(state, FBStateCancelled, FBStateChosen)
}

// State reports whether the user is browsing, has chosen paths or has cancelled.
func (w *Filebrowser) State() FBState {
	return w.state.State
}

// Refresh rescans the current directory.
func (w *Filebrowser) Refresh() {
	w.Stale()
	w.state.Reload()
}

// Execute submits the current selection.
func (w *Filebrowser) Execute() {
	w.Stale()
	w.state.Submit()
}

// CancelDialog reports cancellation without accepting paths.
func (w *Filebrowser) CancelDialog() {
	w.Stale()
	w.state.Finish(FBStateCancelled)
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
	count, _ := w.state.CountSelected(false)

	return count
}

// Count returns the visible entry count, including the parent directory.
func (w *Filebrowser) Count() int {
	return w.state.VisibleCount()
}

// List returns the browser's fixed listing, or nil before initialization and after release.
func (w *Filebrowser) List() *filelist.Filelist {
	if w.state == nil {
		return nil
	}

	return &w.state.listing
}

// -- execute and cancel ------------------------------------------------

// UpdateExec labels the action "Overwrite" when saving over an existing file.
func (f *dialog) UpdateExec() {
	label := f.Self.Button
	if label == "" {
		label = [...]string{"Open", "Save", "Accept"}[f.Mode]
	}

	if f.Mode == FBModeSave && f.Fname.Text != "" {
		p := filelist.PathResolve(f.Dir(), f.Fname.Text)
		if filelist.PathExists(p) && !filelist.PathIsDir(p) {
			label = "Overwrite"
		}
	}

	if f.BExec.TextValue() != label {
		f.BExec.SetText(label)
		f.BExec.Invalidate()
	}
}

// Finish records the dialog state, saves successful choices in recent places and emits a submit event.
func (f *dialog) Finish(state FBState) {
	f.State = state
	if state != FBStateChosen {
		f.Result = nil
	}

	if state == FBStateChosen {
		f.Places().AddRecent(f.Dir())
		f.SaveBookmarks()
	}

	rasm.Emit(f.Self, rasm.EvSubmit, nil, float64(state), 0)
}

// Submit resolves the current choice or enters a typed directory.
func (f *dialog) Submit() {
	f.Result = nil
	if f.Mode == FBModeDirectory {
		f.fbSubmitDirectory()

		return
	}

	typed := f.Fname.Text
	p := filelist.PathResolve(f.Dir(), typed)

	if typed != "" && filelist.PathIsDir(p) { // a typed folder: go there
		f.Fname.Text = ""
		f.Navigate(p, true)

		return
	}

	if f.fbSubmitSelection() {
		return
	}

	if typed == "" { // no name: a selected folder opens
		a := f.VisEntry(f.Active())
		if a != nil && a.Sel && a.Kind != filelist.FBKindFile {
			f.OpenEntry(f.Active())
		}

		return
	}

	if f.Mode == FBModeOpen && !filelist.PathExists(p) {
		f.Err = "File not found: " + typed
		f.listing.Invalidate()

		return
	}

	f.fbChoose([]string{p})
}

func visibleControls(children ...*rasm.Base) []*rasm.Base {
	for i, child := range children {
		if !child.Visible() {
			children[i] = nil
		}
	}

	return children
}

func (f *dialog) fbChoose(paths []string) {
	f.Result = paths
	f.Finish(FBStateChosen)
}

// fbSubmitDirectory chooses the sole selected folder or defaults to the current directory.
func (f *dialog) fbSubmitDirectory() {
	p := f.Dir()
	if count, last := f.CountSelected(false); count == 1 {
		p = filelist.PathJoin(f.Dir(), f.VisEntry(last).Name)
	}

	f.fbChoose([]string{filelist.PathStripSlash(p)})
}

// fbSubmitSelection is several selected files ("multiple").
func (f *dialog) fbSubmitSelection() bool {
	n, _ := f.CountSelected(true)
	if f.Mode != FBModeOpen || !f.Multiple || n < 2 {
		return false
	}

	v := make([]string, 0, n)

	for i := range f.VisibleCount() {
		e := f.VisEntry(i)
		if e.Sel && e.Kind == filelist.FBKindFile {
			v = append(v, filelist.PathJoin(f.Dir(), e.Name))
		}
	}

	f.fbChoose(v)

	return true
}

func (f *dialog) bind() {
	f.OnNavigate = f.navigated
	f.OnSubmit = f.Submit
	f.OnCancel = func() { f.Finish(FBStateCancelled) }
	f.BExec.OnClick = f.OnSubmit
	f.BCancel.OnClick = f.OnCancel

	f.OnHidden = func(hidden bool) {
		f.BHidden.Value = scalar.Btof(hidden)
		f.BHidden.Invalidate()
	}
	f.FieldText = func() string { return f.Fname.Text }
	f.OnSelect = f.setFilename
}

func (f *dialog) navigated(valid bool) {
	f.Path.Text = f.Dir()
	f.Path.Invalidate()

	if !valid {
		return
	}

	f.BPrev.SetEnabled(f.CanGoBack())
	f.BNext.SetEnabled(f.CanGoForward())

	_, ok := filelist.PathParent(f.Dir())
	f.BParent.SetEnabled(ok)

	f.UpdateExec()
	rasm.Emit(f.Self, rasm.EvChange, nil, 0, 0)
}

func (f *dialog) setFilename(name string) {
	f.Fname.Text = name
	f.Fname.Invalidate()
	f.UpdateExec()
}
