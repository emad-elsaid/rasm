// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/fsmenu"
	"github.com/emad-elsaid/rasm/widgets/internal/filemodel"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/toggle"

	"github.com/emad-elsaid/rasm/widgets/text"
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

	state *filemodel.Browser
	list  *filelist.Filelist
	lists [FBCatNum]*fsmenu.Fsmenu
}

// New browses directory and submits the selected paths or an empty slice on cancellation.
func New(directory string, o Opt) *Filebrowser {
	widget := &Filebrowser{list: filelist.New()}
	rasm.InitBase(widget)

	f := filemodel.Of(widget.list.FileLink())

	f.HistoryLimit, f.RecentLimit = o.HistoryLimit, o.RecentLimit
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

func fbButton(f *filemodel.Browser, icon icons.Icon, label, tip string, cb func()) *button.Button {
	b := button.New(label, button.Opt{})
	f.Self.BaseWidget().Add(b)

	if !icon.IsZero() {
		b.Icon = icon
	}

	b.Desc = tip
	b.OnClick = cb

	return b
}

func fbBuildHeader(f *filemodel.Browser) {
	f.BPrev = fbButton(f, icons.Back(), "", "Move to previous folder", func() { filemodel.GoBack(f) })
	f.BNext = fbButton(f, icons.Forward(), "", "Move to next folder", func() { filemodel.GoForward(f) })
	f.BParent = fbButton(f, icons.FileParent(), "", "Move to parent directory", func() { filemodel.GoParent(f) })
	f.BRefresh = fbButton(f, icons.FileRefresh(), "", "Refresh the file list", func() { filemodel.Reload(f) })
	f.BNewDir = fbButton(f, icons.Newfolder(), "", "Create a new folder", func() { filemodel.CreateFolder(f) })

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

	f.BHidden.Icon = icons.HideOn()
	f.BHidden.IconOn = icons.HideOff()
}

func fbBuildSide(w *Filebrowser) {
	f := w.state

	f.Side = column.New(column.Opt{})
	f.Self.BaseWidget().Add(f.Side)

	rd := rasm.RendererOf(f.Side)

	f.Side.Padding = int(fbMargin * float32(rd.Unit()))

	f.Side.Spacing = int(0.2 * float32(rd.Unit()))

	for c, title := range [FBCatNum]string{"Volumes", "System", "Bookmarks", "Recent"} {
		w.lists[c] = fsmenu.New()
		w.lists[c].BindPlaces(filemodel.PlacesLink(f, FBCategory(c)))
		f.Side.Add(panel.New(title, panel.Opt{}, w.lists[c]))
	}
}

func fbBuildExec(f *filemodel.Browser) {
	f.Fname = text.New("", "", text.Opt{})
	f.Fname.Desc = "File name"
	f.Fname.OnChange = func() {
		// Entering a folder name or path navigates there.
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

	f.BCancel = fbButton(f, icons.Icon{}, "Cancel", "", func() { filemodel.Finish(f, FBStateCancelled) })
	f.BExec = fbButton(f, icons.Icon{}, "", "", func() { filemodel.Submit(f) })
	f.BExec.SetActiveDefault(true)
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

func fbBarH(rd *rasm.Renderer) int {
	return rasm.IRound(fbBarScale*float32(rd.Unit())) + 2*int(fbMargin*float32(rd.Unit()))
}

func fbArrangeHeader(rd *rasm.Renderer, f *filemodel.Browser, x, y, w int) {
	u := float32(rd.Unit())
	sp := int(fbSpace * u)
	margin := int(fbMargin * u)
	bh := rasm.IRound(fbBarScale * u)

	by := y + margin
	searchW := min(int(fbSearchMaxW*u), max(int(fbSearchMinW*u), w/5))
	left := x + margin
	right := x + w - margin - bh

	f.RHeader = rasm.R(x, y, w, fbBarH(rd))
	left = fbArrangeAligned(rd, []rasm.Widget{f.BPrev, f.BNext, f.BParent, f.BRefresh}, left, by, bh) + sp
	left = fbArrangeAligned(rd, []rasm.Widget{f.BNewDir}, left, by, bh) + sp

	fbArrangeAligned(rd, []rasm.Widget{f.BHidden}, right, by, bh)

	right -= sp + searchW
	rasm.Arrange(f.SearchF, right, by, searchW, bh, rd)

	rasm.Arrange(f.Path, left, by, max(int(2*u), right-sp-left), bh, rd)
}

// fbArrangeExec places Cancel before the execution button.
func fbArrangeExec(rd *rasm.Renderer, f *filemodel.Browser, x, y, w int) {
	u := float32(rd.Unit())
	sp := int(fbSpace * u)
	margin := int(fbMargin * u)
	bh := rasm.IRound(fbBarScale * u)

	by := y + margin
	execW := fbNaturalAtLeast(rd, f.BExec, int(fbButtonMinW*u))
	cancelW := fbNaturalAtLeast(rd, f.BCancel, int(fbButtonMinW*u))

	right := x + w - margin - execW

	f.RExec = rasm.R(x, y, w, fbBarH(rd))
	rasm.Arrange(f.BExec, right, by, execW, bh, rd)

	right -= sp + cancelW
	rasm.Arrange(f.BCancel, right, by, cancelW, bh, rd)

	dw := min(fbNaturalAtLeast(rd, f.FilterDD, int(fbFilterMinW*u)), max(int(fbFilterMinW*u), w/3))
	if len(f.Filters) > 0 {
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
	fbArrangeExec(rd, f, mx, w.Y+w.H-fbBarH(rd), mw)
	rasm.Arrange(f.List, mx, w.Y+fbBarH(rd), mw, max(0, w.H-2*fbBarH(rd)), rd)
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
	return fbNaturalW * rd.Unit(), fbNaturalH * rd.Unit()
}

// -- the node ----------------------------------------------------------

// Key dispatches browser navigation and selection shortcuts.
func (w *Filebrowser) Key(e *rasm.InputEvent) int {
	return filemodel.Keymap(w.state, e)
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

func fbRunDialog(hostWin rasm.HostWindow, ctx *rasm.Context, f *filemodel.Browser) {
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
