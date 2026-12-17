// The file browser: Blender's File Browser composite, its keymap, properties,
// file operations and the blocking dialog. Port of upstream
// kit/intern/kit_filebrowser.c and kit_fileops.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/filelist"
	"github.com/emad-elsaid/bui-go/kit/widgets/fsmenu"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"

	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

// Layout and limits (kit_filebrowser_intern.h).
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
	kit.Base

	state *filemodel.Browser
	list  *filelist.Filelist
	lists [FBCatNum]*fsmenu.Fsmenu
}

// New browses directory and submits the selected paths or an empty slice on cancellation.
func New(directory string, o Opt) *Filebrowser {
	widget := &Filebrowser{list: filelist.New()}
	kit.InitBase(widget)
	f := filemodel.Of(widget.list)
	f.Self = widget
	widget.state = f

	fbBuildHeader(f)
	fbBuildSide(widget)
	widget.Add(widget.list)
	fbBuildExec(f)

	filemodel.PlacesRead(f)
	filemodel.Navigate(f, ".", false)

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
		ch, sub := o.OnChange, o.OnSubmit
		kit.On(widget, kit.Handlers{
			Change: func(kit.Widget) {
				if ch != nil {
					ch(widget.Dir())
				}
			},
			Submit: func(_ kit.Widget, accepted, _ float64) {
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

	return widget
}

// WidgetInfo exposes the browser as an interactive group.
func (w *Filebrowser) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "filebrowser", A11yRole: kit.RoleGroup, Flags: kit.ClsInteractive}
}

// -- building the parts ------------------------------------------------

func fbButton(f *filemodel.Browser, icon, label, tip string, cb func()) *button.Button {
	b := button.New(label, button.Opt{})
	f.Self.BaseWidget().Add(b)
	if icon != "" {
		b.Icon = kit.IconsLookup(icon)
	}
	b.Desc = tip
	b.OnClick = cb

	return b
}

func fbBuildHeader(f *filemodel.Browser) {
	f.BPrev = fbButton(f, "BACK", "", "Move to previous folder", func() { filemodel.GoBack(f) })
	f.BNext = fbButton(f, "FORWARD", "", "Move to next folder", func() { filemodel.GoForward(f) })
	f.BParent = fbButton(f, "FILE_PARENT", "", "Move to parent directory", func() { filemodel.GoParent(f) })
	f.BRefresh = fbButton(f, "FILE_REFRESH", "", "Refresh the file list", func() { filemodel.Reload(f) })
	f.BNewDir = fbButton(f, "NEWFOLDER", "", "Create a new folder", func() { filemodel.CreateFolder(f) })

	f.Path = text.New("", "", text.Opt{})
	f.Path.Desc = "Directory path"
	f.Path.OnChange = func() { filemodel.Navigate(f, f.Path.Text, true) }
	f.Self.BaseWidget().Add(f.Path)

	f.SearchF = search.New("", search.Opt{})
	f.SearchF.Placeholder = "Filter"
	f.SearchF.OnChange = func() { filemodel.SearchSet(f, f.SearchF.TextValue()) }
	f.Self.BaseWidget().Add(f.SearchF)

	f.BHidden = toggle.New("", false, toggle.Opt{})
	f.BHidden.Desc = "Show hidden dot files (Ctrl+H)"
	f.BHidden.OnChange = func() { filemodel.FilterSort(f) }
	f.Self.BaseWidget().Add(f.BHidden)
	f.BHidden.Icon = kit.IconsLookup("HIDE_ON")
	f.BHidden.IconOn = kit.IconsLookup("HIDE_OFF")
}

var fbCategoryTitles = [FBCatNum]string{"Volumes", "System", "Bookmarks", "Recent"}

func fbBuildSide(w *Filebrowser) {
	f := w.state
	f.Side = column.New(column.Opt{})
	f.Self.BaseWidget().Add(f.Side)
	rd := kit.RendererOf(f.Side)
	f.Side.Padding = int(fbMargin * float32(rd.Unit()))

	f.Side.Spacing = int(0.2 * float32(rd.Unit()))

	for c := range FBCatNum {
		w.lists[c] = fsmenu.New()
		filemodel.BindPlaces(w.lists[c], f, FBCategory(c))
		f.Side.Add(panel.New(fbCategoryTitles[c], panel.Opt{}, w.lists[c]))
	}
}

func fbBuildExec(f *filemodel.Browser) {
	f.Fname = text.New("", "", text.Opt{})
	f.Fname.Desc = "File name"
	f.Fname.OnChange = func() {
		// file_filename_enter_handle: a folder name (or path) goes there
		if f.Fname.Text != "" {
			p := filemodel.PathResolve(f.Dir, f.Fname.Text)
			if filemodel.PathIsDir(p) {
				f.Fname.Text = ""
				filemodel.Navigate(f, p, true)

				return
			}
		}
		filemodel.UpdateExec(f)
	}
	f.Self.BaseWidget().Add(f.Fname)

	f.FilterDD = dropdown.New("", nil, "", dropdown.Opt{})
	f.FilterDD.OnChange = func() { filemodel.FilterSort(f) }
	f.Self.BaseWidget().Add(f.FilterDD)
	f.BCancel = fbButton(f, "", "Cancel", "", func() { filemodel.Finish(f, FBStateCancelled) })
	f.BExec = fbButton(f, "", "", "", func() { filemodel.Submit(f) })
	f.BExec.SetActiveDefault(true) // row.active_default_set(true)
}

// Destroy releases directory entries, places and dialog state.
func (w *Filebrowser) Destroy() {
	f := w.state

	f.Confirm = ""
	filemodel.EntriesFree(f)
	filemodel.PlacesFree(f)
	filemodel.FiltersFree(f)
	f.HistoryFree()

	f.Result = nil
	f.ExecLabel = ""
	w.state = nil
	w.list = nil
	clear(w.lists[:])
}

// -- layout and drawing ------------------------------------------------

// fbArrangeShown shows or hides a part from arrange (no relayout request).
func fbArrangeShown(rd *kit.Renderer, widget kit.Widget, on bool, x, y, w, h int) {
	c := widget.BaseWidget()
	if on {
		c.SetLayoutVisible(true)
	} else {
		c.SetLayoutVisible(false)
	}
	if on {
		kit.Arrange(c, x, y, w, h, rd)
	} else {
		kit.Arrange(c, x, y, 0, 0, rd)
	}
}

func fbNaturalAtLeast(rd *kit.Renderer, c kit.Widget, minimum int) int {
	w := kit.NaturalW(c, rd)

	return max(w, minimum)
}

// fbArrangeAligned is an aligned row (UI_block_align_begin): only the ends
// are rounded. Returns the end x.
func fbArrangeAligned(rd *kit.Renderer, row []kit.Widget, x, y, size int) int {
	for i, widget := range row {
		child := widget.BaseWidget()

		switch {
		case len(row) == 1:
			child.Corners = kit.CnrAll
		case i == 0:
			child.Corners = kit.CnrTL | kit.CnrBL
		case i == len(row)-1:
			child.Corners = kit.CnrTR | kit.CnrBR
		default:
			child.Corners = 0
		}
		kit.Arrange(widget, x+i*size, y, size, size, rd)
	}

	return x + len(row)*size
}

func fbBarH(rd *kit.Renderer) int {
	return kit.IRound(fbBarScale*float32(rd.Unit())) + 2*int(fbMargin*float32(rd.Unit()))
}

// fbArrangeHeader is FILEBROWSER_PT_directory_path.
func fbArrangeHeader(rd *kit.Renderer, f *filemodel.Browser, x, y, w int) {
	u := float32(rd.Unit())
	sp := int(fbSpace * u)
	margin := int(fbMargin * u)
	bh := kit.IRound(fbBarScale * u)

	by := y + margin
	searchW := min(int(fbSearchMaxW*u), max(int(fbSearchMinW*u), w/5))
	left := x + margin
	right := x + w - margin - bh

	f.RHeader = kit.R(x, y, w, fbBarH(rd))
	left = fbArrangeAligned(rd, []kit.Widget{f.BPrev, f.BNext, f.BParent, f.BRefresh}, left, by, bh) + sp
	left = fbArrangeAligned(rd, []kit.Widget{f.BNewDir}, left, by, bh) + sp

	fbArrangeAligned(rd, []kit.Widget{f.BHidden}, right, by, bh)
	right -= sp + searchW
	kit.Arrange(f.SearchF, right, by, searchW, bh, rd)

	kit.Arrange(f.Path, left, by, max(int(2*u), right-sp-left), bh, rd)
}

// fbArrangeExec is file_panel_execution_buttons_draw: Cancel then execute
// (Windows: swapped; Windows is deferred).
func fbArrangeExec(rd *kit.Renderer, f *filemodel.Browser, x, y, w int) {
	u := float32(rd.Unit())
	sp := int(fbSpace * u)
	margin := int(fbMargin * u)
	bh := kit.IRound(fbBarScale * u)

	by := y + margin
	execW := fbNaturalAtLeast(rd, f.BExec, int(fbButtonMinW*u))
	cancelW := fbNaturalAtLeast(rd, f.BCancel, int(fbButtonMinW*u))

	right := x + w - margin - execW
	f.RExec = kit.R(x, y, w, fbBarH(rd))
	kit.Arrange(f.BExec, right, by, execW, bh, rd)
	right -= sp + cancelW
	kit.Arrange(f.BCancel, right, by, cancelW, bh, rd)

	dw := min(fbNaturalAtLeast(rd, f.FilterDD, int(fbFilterMinW*u)), max(int(fbFilterMinW*u), w/3))
	if len(f.Filters) > 0 {
		right -= sp + dw
	}
	fbArrangeShown(rd, f.FilterDD, len(f.Filters) > 0, right, by, dw, bh)
	fbArrangeShown(rd, f.Fname, f.Mode != kit.FBModeDirectory, x+margin, by,
		max(int(2*u), right-sp-x-margin), bh)
}

// Arrange lays out the sidebar, listing and controls to fit the available width.
func (w *Filebrowser) Arrange(rd *kit.Renderer) {
	f := w.state
	u := float32(rd.Unit())
	sideW := 0

	switch {
	case float32(w.W) >= fbSideAreaWide*u:
		sideW = int(fbSideW * u)
	case float32(w.W) >= fbSideAreaNarrow*u:
		sideW = int(fbSideWNarrow * u)
	}
	f.RSide = kit.R(w.X, w.Y, sideW, w.H)
	fbArrangeShown(rd, f.Side, sideW > 0, w.X, w.Y, sideW, w.H)
	mx, mw := w.X+sideW, w.W-sideW
	fbArrangeHeader(rd, f, mx, w.Y, mw)
	fbArrangeExec(rd, f, mx, w.Y+w.H-fbBarH(rd), mw)
	kit.Arrange(f.List, mx, w.Y+fbBarH(rd), mw, max(0, w.H-2*fbBarH(rd)), rd)
}

// Draw paints the region backgrounds outside the file list.
func (w *Filebrowser) Draw(rd *kit.Renderer) {
	f := w.state
	header := kit.ColorOver(rd.Theme.FileHeader, rd.Theme.FileBack)
	rd.Fill(float32(f.RSide.Xmin), float32(f.RSide.Ymin), float32(f.RSide.W()), float32(f.RSide.H()),
		rd.Theme.RegionBg)
	rd.Fill(float32(f.RHeader.Xmin), float32(f.RHeader.Ymin), float32(f.RHeader.W()),
		float32(f.RHeader.H()), header)
	rd.Fill(float32(f.RExec.Xmin), float32(f.RExec.Ymin), float32(f.RExec.W()),
		float32(f.RExec.H()), header)
}

// Measure returns the pixel size of a 30 by 18 UI unit browser.
func (w *Filebrowser) Measure(rd *kit.Renderer) (int, int) {
	return fbNaturalW * rd.Unit(), fbNaturalH * rd.Unit()
}

// -- the node ----------------------------------------------------------

// Key dispatches browser navigation and selection shortcuts.
func (w *Filebrowser) Key(e *kit.InputEvent) int {
	return filemodel.Keymap(w.state, e)
}

// -- the blocking dialog (WM_event_add_fileselect as a temp window) ----

var fbDialogTitles = [...]string{"Open", "Save As", "Select Folder"}

// FileDialog requires the factory to return a non-nil window on success.
func FileDialog(
	newWindow func(string, *kit.Context, int, int) (kit.HostWindow, error),
	title string,
	mode kit.FBMode,
	dir, file string,
	filters []string,
	multiple bool,
) ([]string, int, error) {
	if newWindow == nil {
		return nil, -1, kit.ErrNoHost
	}
	fb := New(dir, Opt{Mode: mode, Multiple: multiple, Filters: filters, File: file})
	f := fb.state
	ctx := kit.NewContext(fb)
	menu.Bind(ctx)
	t := title
	if t == "" {
		t = fbDialogTitles[f.Mode] // the clamped mode, as the C reads FB(fb)->mode
	}
	w, h := fb.DialogSize()
	win, err := newWindow(t, ctx, w, h)
	if err == nil && win == nil {
		err = kit.ErrNoHost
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

func fbRunDialog(hostWin kit.HostWindow, ctx *kit.Context, f *filemodel.Browser) {
	hostWin.Show()

	for hostWin.IsOpen() && f.State == FBStateBrowsing && hostWin.Pump() != 0 {
		if !ctx.NeedsRender() {
			time.Sleep(4 * time.Millisecond)
		}
	}
}

func fbCloseDialog(win kit.HostWindow) {
	if win.IsOpen() {
		win.Close()
	}
	win.Free()
}
