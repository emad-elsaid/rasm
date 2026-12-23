// SPDX-License-Identifier: GPL-3.0-or-later

// Package filebrowser provides a directory browser and a blocking file dialog.
package filebrowser

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/icons"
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

	state *filelist.Browser
}

// New browses directory and submits the selected paths or an empty slice on cancellation.
func New(directory string, o Opt) *Filebrowser {
	widget := &Filebrowser{state: filelist.New().Browser()}
	rasm.InitBase(widget)

	f := widget.state

	f.HistoryLimit, f.RecentLimit = o.HistoryLimit, o.RecentLimit
	f.Self = widget

	fbBuildHeader(f)
	fbBuildSide(f)
	widget.Add(f.List)
	fbBuildExec(f)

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

func fbButton(f *filelist.Browser, icon icons.Icon, label, tip string, cb func()) *button.Button {
	b := button.New(label, button.Opt{})
	f.Self.BaseWidget().Add(b)

	if !icon.IsZero() {
		b.Icon = icon
	}

	b.Desc = tip
	b.OnClick = cb

	return b
}

func fbBuildHeader(f *filelist.Browser) {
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
	f.BHidden.OnChange = f.FilterSort
	f.Self.BaseWidget().Add(f.BHidden)

	f.BHidden.Icon = icons.HideOn()
	f.BHidden.IconOn = icons.HideOff()
}

func fbBuildSide(f *filelist.Browser) {
	f.Side = column.New(column.Opt{})
	f.Self.BaseWidget().Add(f.Side)

	rd := rasm.RendererOf(f.Side)

	f.Side.Padding = int(fbMargin * float32(rd.Unit()))

	f.Side.Spacing = int(0.2 * float32(rd.Unit()))

	for c, title := range [FBCatNum]string{"Volumes", "System", "Bookmarks", "Recent"} {
		menu := fsmenu.New()
		menu.BindPlaces(f, FBCategory(c))

		f.Side.Add(panel.New(title, panel.Opt{}, menu))
	}
}

func fbBuildExec(f *filelist.Browser) {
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
	f.FilterDD.OnChange = f.FilterSort
	f.Self.BaseWidget().Add(f.FilterDD)

	f.BCancel = fbButton(f, icons.Icon{}, "Cancel", "", func() { f.Finish(FBStateCancelled) })
	f.BExec = fbButton(f, icons.Icon{}, "", "", f.Submit)
	f.BExec.SetActiveDefault(true)
}

// Destroy releases directory entries, places and dialog state.
func (w *Filebrowser) Destroy() {
	f := w.state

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
func fbArrangeShown(rd *rasm.Renderer, widget rasm.Widget, on bool, x, y, w, h int) {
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

func fbNaturalAtLeast(rd *rasm.Renderer, c rasm.Widget, minimum int) int {
	w := rasm.NaturalW(c, rd)

	return max(w, minimum)
}

// fbArrangeAligned rounds only the outer ends of the row and returns its end x.
func fbArrangeAligned(rd *rasm.Renderer, row []rasm.Widget, x, y, size int) int {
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

		rasm.Arrange(widget, x+i*size, y, size, size, rd)
	}

	return x + len(row)*size
}

func fbArrangeHeader(rd *rasm.Renderer, f *filelist.Browser, x, y, w int) {
	u := float32(rd.Unit())
	sp := int(fbSpace * u)
	margin := int(fbMargin * u)
	bh := core.IRound(fbBarScale * u)

	by := y + margin
	searchW := min(int(fbSearchMaxW*u), max(int(fbSearchMinW*u), w/5))
	left := x + margin
	right := x + w - margin - bh

	f.RHeader = rasm.R(x, y, w, bh+2*margin)
	left = fbArrangeAligned(rd, []rasm.Widget{f.BPrev, f.BNext, f.BParent, f.BRefresh}, left, by, bh) + sp
	left = fbArrangeAligned(rd, []rasm.Widget{f.BNewDir}, left, by, bh) + sp

	fbArrangeAligned(rd, []rasm.Widget{f.BHidden}, right, by, bh)

	right -= sp + searchW
	rasm.Arrange(f.SearchF, right, by, searchW, bh, rd)

	rasm.Arrange(f.Path, left, by, max(int(2*u), right-sp-left), bh, rd)
}

// fbArrangeExec places Cancel before the execution button.
func fbArrangeExec(rd *rasm.Renderer, f *filelist.Browser, x, y, w int) {
	u := float32(rd.Unit())
	sp := int(fbSpace * u)
	margin := int(fbMargin * u)
	bh := core.IRound(fbBarScale * u)

	by := y + margin
	execW := fbNaturalAtLeast(rd, f.BExec, int(fbButtonMinW*u))
	cancelW := fbNaturalAtLeast(rd, f.BCancel, int(fbButtonMinW*u))

	right := x + w - margin - execW

	f.RExec = rasm.R(x, y, w, bh+2*margin)
	rasm.Arrange(f.BExec, right, by, execW, bh, rd)

	right -= sp + cancelW
	rasm.Arrange(f.BCancel, right, by, cancelW, bh, rd)

	dw := 0

	if len(f.Filters) > 0 {
		minW := int(fbFilterMinW * u)

		dw = min(fbNaturalAtLeast(rd, f.FilterDD, minW), max(minW, w/3))

		right -= sp + dw
	}

	fbArrangeShown(rd, f.FilterDD, len(f.Filters) > 0, right, by, dw, bh)
	fbArrangeShown(rd, f.Fname, f.Mode != FBModeDirectory, x+margin, by,
		max(int(2*u), right-sp-x-margin), bh)
}

// Arrange lays out the sidebar, listing and controls to fit the available width.
func (w *Filebrowser) Arrange(rd *rasm.Renderer) {
	f := w.state
	u := float32(rd.Unit())
	sideW := 0

	switch {
	case float32(w.W) >= fbSideAreaWide*u:
		sideW = int(fbSideW * u)
	case float32(w.W) >= fbSideAreaNarrow*u:
		sideW = int(fbSideWNarrow * u)
	}

	f.RSide = rasm.R(w.X, w.Y, sideW, w.H)
	fbArrangeShown(rd, f.Side, sideW > 0, w.X, w.Y, sideW, w.H)

	mx, mw := w.X+sideW, w.W-sideW
	fbArrangeHeader(rd, f, mx, w.Y, mw)

	barH := f.RHeader.H()
	fbArrangeExec(rd, f, mx, w.Y+w.H-barH, mw)
	rasm.Arrange(f.List, mx, w.Y+barH, mw, max(0, w.H-2*barH), rd)
}

// Draw paints the region backgrounds outside the file list.
func (w *Filebrowser) Draw(rd *rasm.Renderer) {
	f := w.state
	header := rasm.ColorOver(rd.Theme.FileHeader, rd.Theme.FileBack)
	rd.Fill(float32(f.RSide.Xmin), float32(f.RSide.Ymin), float32(f.RSide.W()), float32(f.RSide.H()),
		rd.Theme.RegionBg)
	rd.Fill(float32(f.RHeader.Xmin), float32(f.RHeader.Ymin), float32(f.RHeader.W()),
		float32(f.RHeader.H()), header)
	rd.Fill(float32(f.RExec.Xmin), float32(f.RExec.Ymin), float32(f.RExec.W()),
		float32(f.RExec.H()), header)
}

// Measure returns the pixel size of a 30 by 18 UI unit browser.
func (w *Filebrowser) Measure(rd *rasm.Renderer) (int, int) {
	u := rd.Unit()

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

func fbRunDialog(hostWin rasm.HostWindow, ctx *rasm.Context, f *filelist.Browser) {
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
	w.state.ApplyFile(name)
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
	w.state.FilterSort()
	w.Relayout()
	w.Invalidate()
}

// SetFilter selects the nearest available filter index.
func (w *Filebrowser) SetFilter(index int) {
	rasm.Stale(w)

	f := w.state
	if f.FilterDD != nil {
		f.FilterDD.Value = float64(core.ClampI(index, 0, max(0, len(f.Filters)-1)))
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

	if button := w.state.BHidden; button != nil {
		button.Value = core.Btof(show)
		rasm.Invalidate(button)
	}

	w.state.FilterSort()
}

// ShowHidden reports whether hidden entries are shown.
func (w *Filebrowser) ShowHidden() bool {
	return w.state.ShowHidden()
}

// SetSort orders entries by name, modification time or size.
func (w *Filebrowser) SetSort(order FBSort) {
	rasm.Stale(w)

	w.state.Sort = min(max(order, FBSortAlpha), FBSortSize)
	w.state.FilterSort()
}

// Sort returns the active sort column.
func (w *Filebrowser) Sort() FBSort {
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
	unit := rasm.RendererOf(w).Unit()

	return fbDialogW * unit, fbDialogH * unit
}

// List returns the browser's file listing.
func (w *Filebrowser) List() *filelist.Filelist {
	if w.state == nil {
		return nil
	}

	return w.state.List
}

// FBMode selects which paths the browser accepts.
type FBMode = filelist.FBMode

const (
	// FBModeOpen selects existing files.
	FBModeOpen = filelist.FBModeOpen
	// FBModeSave accepts a new filename or confirms an overwrite.
	FBModeSave = filelist.FBModeSave
	// FBModeDirectory selects a folder.
	FBModeDirectory = filelist.FBModeDirectory
)

// FBState tracks whether the user is browsing, has chosen paths or has cancelled.
type FBState = filelist.FBState

const (
	// FBStateCancelled marks cancellation without accepting paths.
	FBStateCancelled = filelist.FBStateCancelled
	// FBStateBrowsing keeps the dialog open for input.
	FBStateBrowsing = filelist.FBStateBrowsing
	// FBStateChosen makes the result paths available to the caller.
	FBStateChosen = filelist.FBStateChosen
)

// FBKind distinguishes files, directories and the parent entry.
type FBKind = filelist.FBKind

const (
	// FBKindFile marks a file subject to filename filters.
	FBKindFile = filelist.FBKindFile
	// FBKindDir marks a directory the user can enter.
	FBKindDir = filelist.FBKindDir
	// FBKindParent navigates up one directory and bypasses filtering.
	FBKindParent = filelist.FBKindParent
)

// FBSort selects the name, modification time or size column for sorting.
type FBSort = filelist.FBSort

const (
	// FBSortAlpha orders entries by name.
	FBSortAlpha = filelist.FBSortAlpha
	// FBSortTime orders entries by modification time.
	FBSortTime = filelist.FBSortTime
	// FBSortSize orders entries by byte count.
	FBSortSize = filelist.FBSortSize
)

// FBCategory identifies a places panel in display order.
type FBCategory = filelist.FBCategory

const (
	// FBCatVolumes lists drives and mount points.
	FBCatVolumes = filelist.FBCatVolumes
	// FBCatSystem lists home and standard user directories.
	FBCatSystem = filelist.FBCatSystem
	// FBCatBookmarks lists user-saved directories.
	FBCatBookmarks = filelist.FBCatBookmarks
	// FBCatRecent lists recent directories, newest first.
	FBCatRecent = filelist.FBCatRecent
)

// FBCatNum counts the places panels.
const FBCatNum = filelist.FBCatNum

// FBEntry describes one file, directory or parent row.
type FBEntry = filelist.FBEntry

// FBPlace describes a directory shortcut in the places menu.
type FBPlace = filelist.FBPlace

// FBFilter is one dropdown entry.
type FBFilter = filelist.FBFilter
