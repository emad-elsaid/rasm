// SPDX-License-Identifier: GPL-3.0-or-later

// Package filebrowser provides a directory browser and a blocking file dialog.
package filebrowser

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/fsmenu"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

const (
	fbDialogW        = 50
	fbDialogH        = 30
	fbNaturalW       = 30
	fbNaturalH       = 18
	fbSideW          = 10
	fbSideWNarrow    = 7
	fbSideAreaWide   = 24
	fbSideAreaNarrow = 14
	fbBarScale       = 1.3
	fbMargin         = 0.4
	fbSpace          = 0.25
	fbButtonMinW     = 4
	fbFilterMinW     = 5
	fbSearchMinW     = 4
	fbSearchMaxW     = 8
)

// Filebrowser combines directory navigation, file selection and dialog controls.
type Filebrowser struct {
	rasm.Base

	state *dialog
}

// New browses directory and submits the selected paths or an empty slice on cancellation.
func New(directory string, o Opt) *Filebrowser {
	widget := &Filebrowser{state: &dialog{Browser: filelist.New().Browser()}}
	rasm.InitBase(widget)

	f := widget.state

	f.HistoryLimit, f.RecentLimit = o.HistoryLimit, o.RecentLimit
	f.Self = widget

	fbBuildHeader(f)
	fbBuildSide(f)
	widget.Add(f.List)
	fbBuildExec(f)

	f.bind()
	f.PlacesRead()
	f.Navigate(".", false)

	o.Apply(widget)
	widget.SetMode(o.Mode)

	if o.Multiple {
		widget.SetMultiple(true)
	}

	if len(o.Filters) > 0 {
		widget.SetFilters(o.Filters)
	}

	if o.Button != "" {
		widget.SetButton(o.Button)
	}

	if directory != "" {
		widget.SetDir(directory)
	}

	if o.File != "" {
		widget.SetFile(o.File)
	}

	if o.OnChange != nil || o.OnSubmit != nil {
		fbBindHandlers(widget, o.OnChange, o.OnSubmit)
	}

	return widget
}

func fbBindHandlers(widget *Filebrowser, ch func(string), sub func([]string)) {
	rasm.On(widget, rasm.Handlers{
		Change: func(rasm.Widget) {
			if ch != nil {
				ch(widget.Dir())
			}
		},
		Submit: func(_ rasm.Widget, accepted, _ float64) {
			if sub == nil {
				return
			}

			paths := []string{}
			if accepted > 0 {
				paths = append(paths, widget.Result()...)
			}

			sub(paths)
		},
	})
}

// WidgetInfo exposes the browser as an interactive group.
func (w *Filebrowser) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "filebrowser", A11yRole: rasm.RoleGroup, Flags: rasm.ClsInteractive}
}

func fbButton(f *dialog, icon icons.Icon, label, tip string, cb func()) *button.Button {
	b := button.New(label, button.Opt{})
	f.Self.BaseWidget().Add(b)

	if !icon.IsZero() {
		b.Icon = icon
	}

	b.Desc = tip
	b.OnClick = cb

	return b
}

func fbBuildHeader(f *dialog) {
	f.BPrev = fbButton(f, icons.Back(), "", "Move to previous folder", f.GoBack)
	f.BNext = fbButton(f, icons.Forward(), "", "Move to next folder", f.GoForward)
	f.BParent = fbButton(f, icons.FileParent(), "", "Move to parent directory", f.GoParent)
	f.BRefresh = fbButton(f, icons.FileRefresh(), "", "Refresh the file list", f.Reload)
	f.BNewDir = fbButton(f, icons.Newfolder(), "", "Create a new folder", f.CreateFolder)

	f.Path = text.New("", "", text.Opt{})
	f.Path.Desc = "Directory path"
	f.Path.OnChange = func() { f.Navigate(f.Path.Text, true) }
	f.Self.BaseWidget().Add(f.Path)

	f.SearchF = search.New("", search.Opt{})
	f.SearchF.Placeholder = "Filter"
	f.SearchF.OnChange = func() { f.SearchSet(f.SearchF.TextValue()) }
	f.Self.BaseWidget().Add(f.SearchF)

	f.BHidden = toggle.New("", false, toggle.Opt{})
	f.BHidden.Desc = "Show hidden dot files (Ctrl+H)"
	f.BHidden.OnChange = func() {
		f.Hidden = f.BHidden.Value != 0
		f.FilterSort()
	}
	f.Self.BaseWidget().Add(f.BHidden)

	f.BHidden.Icon = icons.HideOn()
	f.BHidden.IconOn = icons.HideOff()
}

func fbBuildSide(f *dialog) {
	f.Side = column.New(column.Opt{})
	f.Self.BaseWidget().Add(f.Side)

	rd := rasm.RendererOf(f.Side)

	f.Side.Padding = int(fbMargin * float32(rd.Unit()))

	f.Side.Spacing = int(0.2 * float32(rd.Unit()))

	for c, title := range [filelist.FBCatNum]string{"Volumes", "System", "Bookmarks", "Recent"} {
		menu := fsmenu.New()
		menu.BindPlaces(f.Browser, filelist.FBCategory(c))

		f.Side.Add(panel.New(title, panel.Opt{}, menu))
	}
}

func fbBuildExec(f *dialog) {
	f.Fname = text.New("", "", text.Opt{})
	f.Fname.Desc = "File name"
	f.Fname.OnChange = func() {
		// Entering a folder name or path navigates there.
		if f.Fname.Text != "" {
			p := filelist.PathResolve(f.Dir, f.Fname.Text)
			if filelist.PathIsDir(p) {
				f.Fname.Text = ""
				f.Navigate(p, true)

				return
			}
		}

		f.UpdateExec()
	}
	f.Self.BaseWidget().Add(f.Fname)

	f.FilterDD = dropdown.New("", nil, "", dropdown.Opt{})
	f.FilterDD.OnChange = func() {
		f.Filter = int(f.FilterDD.Value)
		f.FilterSort()
	}
	f.Self.BaseWidget().Add(f.FilterDD)

	f.BCancel = fbButton(f, icons.Icon{}, "Cancel", "", func() { f.Finish(FBStateCancelled) })
	f.BExec = fbButton(f, icons.Icon{}, "", "", f.Submit)
	f.BExec.SetActiveDefault(true)
}

// Destroy releases directory entries, places and dialog state.
func (w *Filebrowser) Destroy() {
	f := w.state

	f.OnNavigate, f.OnSelect, f.OnSubmit, f.OnCancel, f.OnHidden, f.FieldText = nil, nil, nil, nil, nil, nil
	f.Confirm = ""
	f.EntriesFree()
	f.PlacesFree()
	f.FiltersFree()
	f.HistoryFree()

	f.Result = nil
	f.ExecLabel = ""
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

func fbNaturalAtLeast(rd *rasm.Renderer, c rasm.Widget, minimum float32) float32 {
	w := rasm.NaturalW(c, rd)

	return max(w, minimum)
}

// fbArrangeAligned rounds only the outer ends of the row and returns its end x.
func fbArrangeAligned(rd *rasm.Renderer, row []rasm.Widget, x, y, size float32) float32 {
	for i, widget := range row {
		child := widget.BaseWidget()

		switch {
		case len(row) == 1:
			child.Corners = rasm.CnrAll
		case i == 0:
			child.Corners = rasm.CnrTL | rasm.CnrBL
		case i == len(row)-1:
			child.Corners = rasm.CnrTR | rasm.CnrBR
		default:
			child.Corners = 0
		}

		rasm.Arrange(widget, x+float32(i)*size, y, size, size, rd)
	}

	return x + float32(len(row))*size
}

func fbArrangeHeader(rd *rasm.Renderer, f *dialog, x, y, w float32) {
	u := rd.LayoutUnit()
	sp := fbSpace * u
	margin := fbMargin * u
	bh := fbBarScale * u

	by := y + margin
	searchW := min(fbSearchMaxW*u, max(fbSearchMinW*u, w/5))
	left := x + margin
	right := x + w - margin - bh

	f.RHeader = rasm.R(x, y, w, bh+2*margin)
	left = fbArrangeAligned(rd, []rasm.Widget{f.BPrev, f.BNext, f.BParent, f.BRefresh}, left, by, bh) + sp
	left = fbArrangeAligned(rd, []rasm.Widget{f.BNewDir}, left, by, bh) + sp

	fbArrangeAligned(rd, []rasm.Widget{f.BHidden}, right, by, bh)

	right -= sp + searchW
	rasm.Arrange(f.SearchF, right, by, searchW, bh, rd)

	rasm.Arrange(f.Path, left, by, max(2*u, right-sp-left), bh, rd)
}

// fbArrangeExec places Cancel before the execution button.
func fbArrangeExec(rd *rasm.Renderer, f *dialog, x, y, w float32) {
	u := rd.LayoutUnit()
	sp := fbSpace * u
	margin := fbMargin * u
	bh := fbBarScale * u

	by := y + margin
	execW := fbNaturalAtLeast(rd, f.BExec, fbButtonMinW*u)
	cancelW := fbNaturalAtLeast(rd, f.BCancel, fbButtonMinW*u)

	right := x + w - margin - execW

	f.RExec = rasm.R(x, y, w, bh+2*margin)
	rasm.Arrange(f.BExec, right, by, execW, bh, rd)

	right -= sp + cancelW
	rasm.Arrange(f.BCancel, right, by, cancelW, bh, rd)

	var dw float32

	if len(f.Filters) > 0 {
		minW := fbFilterMinW * u

		dw = min(fbNaturalAtLeast(rd, f.FilterDD, minW), max(minW, w/3))

		right -= sp + dw
	}

	fbArrangeShown(rd, f.FilterDD, len(f.Filters) > 0, right, by, dw, bh)
	fbArrangeShown(rd, f.Fname, f.Mode != FBModeDirectory, x+margin, by,
		max(2*u, right-sp-x-margin), bh)
}

// Arrange lays out the sidebar, listing and controls to fit the available width.
func (w *Filebrowser) Arrange(rd *rasm.Renderer) {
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
	fbArrangeShown(rd, f.Side, sideW > 0, r.Xmin, r.Ymin, sideW, r.H())

	mx, mw := r.Xmin+sideW, r.W()-sideW
	fbArrangeHeader(rd, f, mx, r.Ymin, mw)

	fbArrangeExec(rd, f, mx, r.Ymax-f.RHeader.H(), mw)
	rasm.Arrange(f.List, mx, f.RHeader.Ymax, mw, max(0, f.RExec.Ymin-f.RHeader.Ymax), rd)
}

// Draw paints the region backgrounds outside the file list.
func (w *Filebrowser) Draw(rd *rasm.Renderer) {
	f := w.state
	header := rasm.ColorOver(rd.Theme.FileHeader, rd.Theme.FileBack)
	rd.Fill(f.RSide.Xmin, f.RSide.Ymin, f.RSide.W(), f.RSide.H(), rd.Theme.RegionBg)
	rd.Fill(f.RHeader.Xmin, f.RHeader.Ymin, f.RHeader.W(), f.RHeader.H(), header)
	rd.Fill(f.RExec.Xmin, f.RExec.Ymin, f.RExec.W(), f.RExec.H(), header)
}

// Measure returns the pixel size of a 30 by 18 UI unit browser.
func (w *Filebrowser) Measure(rd *rasm.Renderer) (float32, float32) {
	u := rd.LayoutUnit()

	return fbNaturalW * u, fbNaturalH * u
}

// -- the node ----------------------------------------------------------

// Key dispatches browser navigation and selection shortcuts.
func (w *Filebrowser) Key(e *rasm.InputEvent) int {
	return w.state.Keymap(e)
}

// FileDialog requires the factory to return a non-nil window on success.
func FileDialog(
	newWindow func(string, *rasm.Context, int, int) (rasm.HostWindow, error),
	title string,
	mode FBMode,
	dir, file string,
	filters []string,
	multiple bool,
) ([]string, int, error) {
	if newWindow == nil {
		return nil, -1, rasm.ErrNoHost
	}

	fb := New(dir, Opt{Mode: mode, Multiple: multiple, Filters: filters, File: file})
	f := fb.state
	ctx := rasm.NewContext(fb)
	menu.Bind(ctx)

	t := title
	if t == "" {
		t = [...]string{"Open", "Save As", "Select Folder"}[f.Mode]
	}

	w, h := fb.DialogSize()
	win, err := newWindow(t, ctx, w, h)

	if err == nil && win == nil {
		err = rasm.ErrNoHost
	}

	if err != nil {
		ctx.Free()
		fb.Free()

		return nil, -1, err
	}

	fbRunDialog(win, ctx, f)

	count := 0
	if f.State == FBStateChosen {
		count = len(f.Result)
	}

	var paths []string

	if count > 0 {
		paths = append([]string(nil), f.Result...)
	}

	fbCloseDialog(win)
	fb.Free()
	ctx.Free()

	return paths, count, nil
}

func fbRunDialog(hostWin rasm.HostWindow, ctx *rasm.Context, f *dialog) {
	hostWin.Show()

	for hostWin.IsOpen() && f.State == FBStateBrowsing && hostWin.Pump() != 0 {
		if !ctx.NeedsRender() {
			time.Sleep(4 * time.Millisecond)
		}
	}
}

func fbCloseDialog(win rasm.HostWindow) {
	if win.IsOpen() {
		win.Close()
	}

	win.Free()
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

	rasm.Stale(w)
	w.state.Navigate(path, false)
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

// SetButton changes the execute button label.
func (w *Filebrowser) SetButton(text string) {
	rasm.Stale(w)

	w.state.ExecLabel = text
	w.state.UpdateExec()
	w.Relayout()
	w.Invalidate()
}

// SetSearch updates the search field and filters the listing.
func (w *Filebrowser) SetSearch(query string) {
	rasm.Stale(w)

	if field := w.state.SearchF; field != nil {
		field.SetTextValue(query)
		w.state.SearchSet(query)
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
	_ = w.state.ReadBookmarks()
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
	w.state.FiltersSet(filters)

	labels := make([]string, len(filters))
	for i, filter := range w.state.Filters {
		labels[i] = filter.Label
	}

	w.state.FilterDD.SetItems(labels)

	w.state.FilterDD.Value = 0
	w.state.FilterSort()
	w.Relayout()
	w.Invalidate()
}

// SetFilter selects the nearest available filter index.
func (w *Filebrowser) SetFilter(index int) {
	rasm.Stale(w)

	f := w.state
	if f.FilterDD != nil {
		f.FilterDD.Value = float64(scalar.ClampI(index, 0, max(0, len(f.Filters)-1)))
		f.Filter = int(f.FilterDD.Value)
		rasm.Invalidate(f.FilterDD)
	}

	f.FilterSort()
}

// Filter returns the active filter index.
func (w *Filebrowser) Filter() int {
	return w.state.FilterIndex()
}

// SetShowHidden controls whether hidden entries appear in the listing.
func (w *Filebrowser) SetShowHidden(show bool) {
	rasm.Stale(w)

	w.state.Hidden = show
	if button := w.state.BHidden; button != nil {
		button.Value = scalar.Btof(show)
		rasm.Invalidate(button)
	}

	w.state.FilterSort()
}

// ShowHidden reports whether hidden entries are shown.
func (w *Filebrowser) ShowHidden() bool {
	return w.state.ShowHidden()
}

// SetSort orders entries by name, modification time or size.
func (w *Filebrowser) SetSort(order filelist.FBSort) {
	rasm.Stale(w)

	w.state.Sort = min(max(order, filelist.FBSortAlpha), filelist.FBSortSize)
	w.state.FilterSort()
}

// Sort returns the active sort column.
func (w *Filebrowser) Sort() filelist.FBSort {
	return w.state.Sort
}

// SetInvert switches between normal and reversed sorting.
func (w *Filebrowser) SetInvert(on bool) {
	rasm.Stale(w)

	w.state.Invert = on
	w.state.FilterSort()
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
	f.DirectoriesOnly = f.Mode == FBModeDirectory
	f.UpdateExec()
	w.Relayout()
	f.FilterSort()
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
	w.state.Reload()
}

// Execute submits the current selection.
func (w *Filebrowser) Execute() {
	rasm.Stale(w)
	w.state.Submit()
}

// CancelDialog closes the dialog without accepting paths.
func (w *Filebrowser) CancelDialog() {
	rasm.Stale(w)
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

// DialogSize returns the preferred dialog width and height in pixels.
func (w *Filebrowser) DialogSize() (int, int) {
	unit := rasm.RendererOf(w).LayoutUnit()

	return scalar.IRound(fbDialogW * unit), scalar.IRound(fbDialogH * unit)
}

// List returns the browser's file listing.
func (w *Filebrowser) List() *filelist.Filelist {
	if w.state == nil {
		return nil
	}

	return w.state.List
}

// FBMode selects which paths the browser accepts.
type FBMode int

const (
	// FBModeOpen selects existing files.
	FBModeOpen FBMode = iota
	// FBModeSave accepts a new filename or confirms an overwrite.
	FBModeSave
	// FBModeDirectory selects a folder.
	FBModeDirectory
)

// FBState tracks whether the user is browsing, has chosen paths or has cancelled.
type FBState int

const (
	// FBStateCancelled marks cancellation without accepting paths.
	FBStateCancelled FBState = -1
	// FBStateBrowsing keeps the dialog open for input.
	FBStateBrowsing FBState = 0
	// FBStateChosen makes the result paths available to the caller.
	FBStateChosen FBState = 1
)

type dialog struct {
	*filelist.Browser
	Self      *Filebrowser
	Mode      FBMode
	State     FBState
	ExecLabel string
	Result    []string

	// Dialog controls.
	BPrev, BNext, BParent, BRefresh, BNewDir *button.Button
	BCancel, BExec                           *button.Button
	Path, Fname                              *text.Text
	SearchF                                  *search.Search
	BHidden                                  *toggle.Toggle
	Side                                     *column.Column

	FilterDD *dropdown.Dropdown

	// region rects, screen space
	RSide, RHeader, RExec rasm.Rect
}

// -- execute and cancel ------------------------------------------------

// UpdateExec labels the action "Overwrite" when saving over an existing file.
func (f *dialog) UpdateExec() {
	labels := [...]string{"Open", "Save", "Accept"}
	typed := f.Fname.Text

	p := filelist.PathResolve(f.Dir, typed)
	overwrite := f.Mode == FBModeSave && typed != "" && filelist.PathExists(p) && !filelist.PathIsDir(p)
	label := labels[f.Mode]

	if overwrite {
		label = "Overwrite"
	} else if f.ExecLabel != "" {
		label = f.ExecLabel
	}

	if f.BExec.Text != label {
		f.BExec.Text = label
		rasm.Relayout(f.BExec)
	}

	rasm.Invalidate(f.BExec)
}

// Finish records the dialog state, saves successful choices in recent places and emits a submit event.
func (f *dialog) Finish(state FBState) {
	f.State = state
	if state == FBStateChosen {
		f.AddRecent(f.Dir)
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
	p := filelist.PathResolve(f.Dir, typed)

	if typed != "" && filelist.PathIsDir(p) { // a typed folder: go there
		f.Fname.Text = ""
		f.Navigate(p, true)

		return
	}

	if f.fbSubmitSelection() {
		return
	}

	if typed == "" { // no name: a selected folder opens
		a := f.VisEntry(f.Active)
		if a != nil && a.Sel && a.Kind != filelist.FBKindFile {
			f.OpenEntry(f.Active)
		}

		return
	}

	if f.Mode == FBModeOpen && !filelist.PathExists(p) {
		f.Err = "File not found: " + typed
		rasm.Invalidate(f.List)

		return
	}

	f.fbChoose([]string{p})
}

func (f *dialog) fbChoose(paths []string) {
	f.Result = paths
	f.Finish(FBStateChosen)
}

// fbSubmitDirectory chooses the sole selected folder or defaults to the current directory.
func (f *dialog) fbSubmitDirectory() {
	p := f.Dir
	if count, last := f.CountSelected(false); count == 1 {
		p = filelist.PathJoin(f.Dir, f.VisEntry(last).Name)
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
			v = append(v, filelist.PathJoin(f.Dir, e.Name))
		}
	}

	f.fbChoose(v)

	return true
}

func (f *dialog) bind() {
	f.OnNavigate = f.navigated
	f.OnSubmit = f.Submit
	f.OnCancel = func() { f.Finish(FBStateCancelled) }
	f.OnHidden = func(hidden bool) {
		f.BHidden.Value = scalar.Btof(hidden)
		rasm.Invalidate(f.BHidden)
	}
	f.FieldText = func() string { return f.Fname.Text }
	f.OnSelect = f.setFilename
}

func (f *dialog) navigated(valid bool) {
	f.Path.Text = f.Dir
	rasm.Invalidate(f.Path)

	if !valid {
		return
	}

	f.BPrev.SetEnabled(len(f.Back) > 0)
	f.BNext.SetEnabled(len(f.Fwd) > 0)

	_, ok := filelist.PathParent(f.Dir)
	f.BParent.SetEnabled(ok)

	f.UpdateExec()
	rasm.Emit(f.Self, rasm.EvChange, nil, 0, 0)
}

func (f *dialog) setFilename(name string) {
	f.Fname.Text = name
	rasm.Invalidate(f.Fname)
	f.UpdateExec()
}
