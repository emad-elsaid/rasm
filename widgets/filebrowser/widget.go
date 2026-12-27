// SPDX-License-Identifier: GPL-3.0-or-later

// Package filebrowser provides a directory browser and a blocking file dialog.
package filebrowser

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"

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
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/textfield"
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
	Directory, Filename       string
	InitialMode               FBMode
	MultiSelect               bool
	HistoryLimit, RecentLimit int
	Filters                   []string
	Button                    string
	OnChange                  func(directory string)
	OnSubmit                  func(paths []string)
	rasm.Base
	children rasm.Container

	state *dialog
}

// Init binds the filebrowser at its final address.
func (w *Filebrowser) Init() {
	if w.Widget() != nil {
		return
	}

	w.state = &dialog{Browser: rasm.Init(&filelist.Filelist{}).Browser()}
	rasm.InitBase(w, w.children.Component())

	f := w.state

	f.HistoryLimit, f.RecentLimit = w.HistoryLimit, w.RecentLimit
	f.Self = w

	fbBuildHeader(f)
	fbBuildSide(f)
	w.children.Add(f.List)
	fbBuildExec(f)

	f.bind()
	f.PlacesRead()

	w.SetMode(w.InitialMode)

	if w.MultiSelect {
		w.SetMultiple(true)
	}

	if len(w.Filters) > 0 {
		w.SetFilters(w.Filters)
	}

	if w.Button != "" {
		w.SetButton(w.Button)
	}

	parent, name := filepath.Split(w.Filename)
	if parent != "" {
		f.Navigate(expandUser(parent), false)
	}

	if f.Dir == "" && w.Directory != "" {
		f.Navigate(expandUser(w.Directory), false)
	}

	if f.Dir == "" {
		f.Navigate(".", false)
	}

	if name != "" {
		f.setFilename(name)
	}

	fbBindHandlers(w)
}

func fbBindHandlers(widget *Filebrowser) {
	rasm.On(widget, rasm.Handlers{
		Change: func(rasm.Widget) {
			if widget.OnChange != nil {
				widget.OnChange(widget.Dir())
			}
		},
		Submit: func(_ rasm.Widget, accepted, _ float64) {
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

// WidgetInfo exposes the browser as an interactive group.
func (w *Filebrowser) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "filebrowser", A11yRole: a11y.RoleGroup, Flags: rasm.ClsInteractive}
}

func fbButton(f *dialog, icon icons.Icon, label, tip string, cb func()) *button.Button {
	b := rasm.Init(&button.Button{Caption: text.Text{Text: label}})
	f.Self.children.Add(b)

	if !icon.IsZero() {
		b.Icon = icon
	}

	b.SetTooltip(tooltip.Text(tip))

	b.OnClick = cb

	return b
}

func fbBuildHeader(f *dialog) {
	f.BPrev = fbButton(f, icons.Back(), "", "Move to previous folder", f.GoBack)
	f.BNext = fbButton(f, icons.Forward(), "", "Move to next folder", f.GoForward)
	f.BParent = fbButton(f, icons.FileParent(), "", "Move to parent directory", f.GoParent)
	f.BRefresh = fbButton(f, icons.FileRefresh(), "", "Refresh the file list", f.Reload)
	f.BNewDir = fbButton(f, icons.Newfolder(), "", "Create a new folder", f.CreateFolder)

	f.Path = rasm.Init(&textfield.TextField{})
	f.Path.SetTooltip(tooltip.Text("Directory path"))

	f.Path.BeforeChange = func() { f.Navigate(f.Path.Text, true) }
	f.Self.children.Add(f.Path)

	f.SearchF = rasm.Init(&search.Search{})
	f.SearchF.Placeholder = "Filter"
	f.SearchF.BeforeChange = func() { f.SearchSet(f.SearchF.TextValue()) }
	f.Self.children.Add(f.SearchF)

	f.BHidden = rasm.Init(&toggle.Toggle{})
	f.BHidden.SetTooltip(tooltip.Text("Show hidden dot files (Ctrl+H)"))

	f.BHidden.BeforeChange = func() {
		f.Hidden = f.BHidden.Value != 0
		f.FilterSort()
	}
	f.Self.children.Add(f.BHidden)

	f.BHidden.Icon = icons.HideOn()
	f.BHidden.IconOn = icons.HideOff()
}

func fbBuildSide(f *dialog) {
	f.Side = rasm.Init(&column.Column{})
	f.Self.children.Add(f.Side)

	f.Side.SetPaddingUnits(fbMargin)
	f.Side.SetSpacingUnits(0.2)

	for c, title := range [filelist.FBCatNum]string{"Volumes", "System", "Bookmarks", "Recent"} {
		places := rasm.Init(&fsmenu.Fsmenu{})
		places.BindPlaces(f.Browser, filelist.FBCategory(c))

		f.Side.Add(rasm.Init(&panel.Panel{Title: title, Content: []rasm.Widget{places}}))
	}
}

func fbBuildExec(f *dialog) {
	f.Fname = rasm.Init(&textfield.TextField{})
	f.Fname.SetTooltip(tooltip.Text("File name"))

	f.Fname.BeforeChange = func() {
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
	f.Self.children.Add(f.Fname)

	f.FilterDD = rasm.Init(&dropdown.Dropdown{})
	f.FilterDD.BeforeChange = func() {
		f.Filter = int(f.FilterDD.Value)
		f.FilterSort()
	}
	f.Self.children.Add(f.FilterDD)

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

func barContent(rd *rasm.Renderer, r rasm.Rect) rasm.Rect {
	margin := fbMargin * rd.LayoutUnit()

	return rasm.R(r.Xmin+margin, r.Ymin+margin, r.W()-2*margin, r.H()-2*margin)
}

func fbArrangeHeader(rd *rasm.Renderer, f *dialog, x, y, w float32) {
	u := rd.LayoutUnit()

	f.RHeader = rasm.R(x, y, w, (fbBarScale+2*fbMargin)*u)

	r := barContent(rd, f.RHeader)
	size := fbBarScale * u
	square := flex.Item{Basis: size}
	flex.Arrange(
		rd,
		r,
		flex.Layout{Align: true, DefaultItem: square},
		&f.BPrev.Base,
		&f.BNext.Base,
		&f.BParent.Base,
		&f.BRefresh.Base,
	)

	r.Xmin = f.BRefresh.LayoutRect.Xmax + fbSpace*u

	searchW := min(fbSearchMaxW*u, max(fbSearchMinW*u, w/5))
	flex.Arrange(
		rd,
		r,
		flex.Layout{GapUnits: fbSpace, Justify: flex.End, Items: []flex.Item{{Basis: searchW}, square}},
		&f.SearchF.Base,
		&f.BHidden.Base,
	)

	r.Xmax = f.SearchF.LayoutRect.Xmin - fbSpace*u

	path := flex.Portion(1)

	path.MinWidth = 2 * u
	flex.Arrange(rd, r, flex.Layout{GapUnits: fbSpace, Items: []flex.Item{square, path}}, &f.BNewDir.Base, &f.Path.Base)
}

// fbArrangeExec places Cancel before the execution button.
func fbArrangeExec(rd *rasm.Renderer, f *dialog, x, y, w float32) {
	u := rd.LayoutUnit()

	f.RExec = rasm.R(x, y, w, (fbBarScale+2*fbMargin)*u)

	r := barContent(rd, f.RExec)
	buttonItem := flex.Item{MinWidth: fbButtonMinW * u}

	var fields []*rasm.Base

	o := flex.Layout{GapUnits: fbSpace, Justify: flex.End}

	f.Fname.SetLayoutVisible(f.Mode != FBModeDirectory)
	f.FilterDD.SetLayoutVisible(len(f.Filters) > 0)

	if f.Fname.Visible() {
		name := flex.Portion(1)

		name.MinWidth = 2 * u

		fields = append(fields, &f.Fname.Base)
		o.Items = append(o.Items, name)
	}

	if f.FilterDD.Visible() {
		minW := fbFilterMinW * u

		fields = append(fields, &f.FilterDD.Base)
		o.Items = append(o.Items, flex.Item{MinWidth: minW, MaxWidth: max(minW, w/3)})
	}

	fields = append(fields, &f.BCancel.Base, &f.BExec.Base)
	o.Items = append(o.Items, buttonItem, buttonItem)
	flex.Arrange(rd, r, o, fields...)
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
	if f.Side.Parent() == &w.Base {
		fbArrangeShown(rd, f.Side, sideW > 0, r.Xmin, r.Ymin, sideW, r.H())
	}

	mx, mw := r.Xmin+sideW, r.W()-sideW
	fbArrangeHeader(rd, f, mx, r.Ymin, mw)

	fbArrangeExec(rd, f, mx, r.Ymax-f.RHeader.H(), mw)

	if f.List.Parent() == &w.Base {
		rasm.Arrange(f.List, mx, f.RHeader.Ymax, mw, max(0, f.RExec.Ymin-f.RHeader.Ymax), rd)
	}
}

// Draw paints the region backgrounds outside the file list.
func (w *Filebrowser) Draw(rd *rasm.Renderer) {
	f := w.state
	header := colors.Over(rd.Theme.FileHeader, rd.Theme.FileBack)
	rd.Fill(f.RSide.Xmin, f.RSide.Ymin, f.RSide.W(), f.RSide.H(), rd.Theme.RegionBg)
	rd.Fill(f.RHeader.Xmin, f.RHeader.Ymin, f.RHeader.W(), f.RHeader.H(), header)
	rd.Fill(f.RExec.Xmin, f.RExec.Ymin, f.RExec.W(), f.RExec.H(), header)
}

// Measure returns the pixel size of a 30 by 18 UI unit browser.
func (w *Filebrowser) Measure(rd *rasm.Renderer) (width, height float32) {
	u := rd.LayoutUnit()

	return fbNaturalW * u, fbNaturalH * u
}

// -- the node ----------------------------------------------------------

// Key dispatches browser navigation and selection shortcuts.
func (w *Filebrowser) Key(e *input.Event) int {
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

	fb := rasm.Init(&Filebrowser{
		Directory:   dir,
		InitialMode: mode,
		MultiSelect: multiple,
		Filters:     filters,
		Filename:    file,
	})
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

	w.Stale()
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

// SetButton changes the execute button label.
func (w *Filebrowser) SetButton(text string) {
	w.Stale()

	w.state.ExecLabel = text
	w.state.UpdateExec()
	w.Relayout()
	w.Invalidate()
}

// SetSearch updates the search field and filters the listing.
func (w *Filebrowser) SetSearch(query string) {
	w.Stale()

	if field := w.state.SearchF; field != nil {
		field.SetTextValue(query)
		w.state.SearchSet(query)
		field.Invalidate()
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
	w.Stale()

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
	w.Stale()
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
	w.Stale()

	f := w.state
	if f.FilterDD != nil {
		f.FilterDD.Value = float64(scalar.Clamp(index, 0, max(0, len(f.Filters)-1)))
		f.Filter = int(f.FilterDD.Value)
		f.FilterDD.Invalidate()
	}

	f.FilterSort()
}

// Filter returns the active filter index.
func (w *Filebrowser) Filter() int {
	return w.state.FilterIndex()
}

// SetShowHidden controls whether hidden entries appear in the listing.
func (w *Filebrowser) SetShowHidden(show bool) {
	w.Stale()

	w.state.Hidden = show
	if hidden := w.state.BHidden; hidden != nil {
		hidden.Value = scalar.Btof(show)
		hidden.Invalidate()
	}

	w.state.FilterSort()
}

// ShowHidden reports whether hidden entries are shown.
func (w *Filebrowser) ShowHidden() bool {
	return w.state.ShowHidden()
}

// SetSort orders entries by name, modification time or size.
func (w *Filebrowser) SetSort(order filelist.FBSort) {
	w.Stale()

	w.state.Sort = scalar.Clamp(order, filelist.FBSortAlpha, filelist.FBSortSize)
	w.state.FilterSort()
}

// Sort returns the active sort column.
func (w *Filebrowser) Sort() filelist.FBSort {
	return w.state.Sort
}

// SetInvert switches between normal and reversed sorting.
func (w *Filebrowser) SetInvert(on bool) {
	w.Stale()

	w.state.Invert = on
	w.state.FilterSort()
}

// Invert reports whether the sorting order is reversed.
func (w *Filebrowser) Invert() bool {
	return w.state.Invert
}

// SetMode updates the listing and action button for the requested dialog mode.
func (w *Filebrowser) SetMode(mode FBMode) {
	w.Stale()

	f := w.state

	f.Mode = scalar.Clamp(mode, FBModeOpen, FBModeDirectory)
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

// CancelDialog closes the dialog without accepting paths.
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

// DialogSize returns the preferred dialog width and height in pixels.
func (w *Filebrowser) DialogSize() (width, height int) {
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
	Path, Fname                              *textfield.TextField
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

	if f.BExec.DisplayText() != label {
		f.BExec.SetText(label)
	}

	f.BExec.Invalidate()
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
		f.List.Invalidate()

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
		f.BHidden.Invalidate()
	}
	f.FieldText = func() string { return f.Fname.Text }
	f.OnSelect = f.setFilename
}

func (f *dialog) navigated(valid bool) {
	f.Path.Text = f.Dir
	f.Path.Invalidate()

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
	f.Fname.Invalidate()
	f.UpdateExec()
}
