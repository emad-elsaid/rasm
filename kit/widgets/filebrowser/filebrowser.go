// The file browser: Blender's File Browser composite, its keymap, properties,
// file operations and the blocking dialog. Port of upstream
// kit/intern/kit_filebrowser.c and kit_fileops.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	text "github.com/emad-elsaid/bui-go/kit/widgets/text"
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

// FBKind distinguishes files, directories and the parent entry.
type FBKind int

const (
	// FBKindFile marks a file subject to filename filters.
	FBKindFile FBKind = iota
	// FBKindDir marks a directory the user can enter.
	FBKindDir
	// FBKindParent navigates up one directory and bypasses filtering.
	FBKindParent
)

// FBSort selects the name, modification time or size column for sorting.
type FBSort int

const (
	// FBSortAlpha orders entries by name.
	FBSortAlpha FBSort = iota
	// FBSortTime orders entries by modification time.
	FBSortTime
	// FBSortSize orders entries by byte count.
	FBSortSize
)

// FBCategory identifies a places panel in display order.
type FBCategory int

const (
	// FBCatVolumes lists drives and mount points.
	FBCatVolumes FBCategory = iota
	// FBCatSystem lists home and standard user directories.
	FBCatSystem
	// FBCatBookmarks lists user-saved directories.
	FBCatBookmarks
	// FBCatRecent lists recent directories, newest first.
	FBCatRecent
)

// FBCatNum counts the places panels.
const FBCatNum = 4

// Layout and limits (kit_filebrowser_intern.h).
const (
	fbHistoryMax     = 64
	fbRecentMax      = 10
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
	fbPlacesPad      = 0.2
	fbWheelRows      = 2
)

// FBEntry is FileDirEntry, reduced to a plain directory listing.
type FBEntry struct {
	Name   string
	Kind   FBKind
	Hidden bool
	Link   bool
	Sel    bool
	Size   int64
	Mtime  time.Time

	// draw_data: filled the first time the row is drawn
	HasDetails bool
	Icon       int
	Date       string
	SizeStr    string
}

// FBPlace is FSMenuEntry.
type FBPlace struct {
	Path  string
	Label string
	Icon  int
}

// FBFilter is one dropdown entry.
type FBFilter struct {
	Label string
	Pats  []string
}

// fileBrowser is FBData shared by a browser and its owned file list.
type fileBrowser struct {
	self      *kit.Node
	mode      kit.FBMode
	multiple  bool
	state     FBState
	dir       string
	execLabel string
	err       string
	confirm   string // path armed for delete
	armedName string // filename field text when armed

	// listing (FileList)
	all         []FBEntry
	vis         []int // visible entries: filtered and sorted
	nvis        int
	active      int // visible index, -1 none
	anchor      int
	sort        FBSort
	invert      bool
	search      string
	filters     []FBFilter
	scrollerHot bool
	today       time.Time
	yesterday   time.Time

	// folder_history.cc
	back []string
	fwd  []string

	// fsmenu
	places        [FBCatNum][]FBPlace
	bookmarksPath string
	bookmarksBad  bool

	result []string

	// parts; bHidden's value is the show-hidden setting
	bPrev, bNext, bParent, bRefresh, bNewDir, path, searchF, bHidden *kit.Node
	side                                                             *kit.Node
	panels                                                           [FBCatNum]*kit.Node
	lists                                                            [FBCatNum]*kit.Node
	list                                                             *kit.Node
	fname, filterDD, bCancel, bExec                                  *kit.Node

	// region rects, screen space
	rSide, rHeader, rExec kit.Rect
}

// Filebrowser combines directory navigation, file selection and dialog controls.
type Filebrowser struct {
	kit.Base
	state *fileBrowser
}

// WidgetInfo exposes the browser as an interactive group.
func (w *Filebrowser) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "filebrowser", A11yRole: kit.RoleGroup, Flags: kit.ClsInteractive}
}

func fileBrowserOf(n *kit.Node) *fileBrowser {
	switch w := n.Widget.(type) {
	case *Filebrowser:
		return w.state
	case *Filelist:
		return w.state
	case *Fsmenu:
		return w.view.f
	default:
		panic("filebrowser: state requested for unrelated widget")
	}
}

// -- keymap ------------------------------------------------------------

type fbAction func(f *fileBrowser, mods int)

func fbActCancel(f *fileBrowser, mods int) {
	fbFinish(f, FBStateCancelled)
}

func fbActParent(f *fileBrowser, mods int) {
	fbGoParent(f)
}

func fbActBack(f *fileBrowser, mods int) {
	fbGoBack(f)
}

func fbActForward(f *fileBrowser, mods int) {
	fbGoForward(f)
}

func fbActDelete(f *fileBrowser, mods int) {
	fbDelete(f, f.active)
}

func fbActRefresh(f *fileBrowser, mods int) {
	fbReload(f)
}

func fbActNewFolder(f *fileBrowser, mods int) {
	fbNewFolder(f)
}

func fbActRename(f *fileBrowser, mods int) {
	fbRenameBegin(f, f.active)
}

func fbActActivate(f *fileBrowser, mods int) {
	fbActivate(f)
}

func fbActBookmark(f *fileBrowser, mods int) {
	fbBookmarkDir(f)
}

func fbActHidden(f *fileBrowser, mods int) {
	if f.bHidden != nil {
		f.bHidden.Value = kit.Btof(!fbShowHidden(f))
		kit.Invalidate(f.bHidden)
	}
	fbFilterSort(f)
}

func fbActUp(f *fileBrowser, mods int) {
	to := 0
	if f.active >= 0 {
		to = f.active - 1
	}
	fbWalk(f, to, mods)
}

func fbActDown(f *fileBrowser, mods int) {
	to := 0
	if f.active >= 0 {
		to = f.active + 1
	}
	fbWalk(f, to, mods)
}

func fbActHome(f *fileBrowser, mods int) {
	fbWalk(f, 0, mods)
}

func fbActEnd(f *fileBrowser, mods int) {
	fbWalk(f, f.nvis-1, mods)
}

func fbPageRows(f *fileBrowser) int {
	return max(1, fbListPageRows(f.list)-1)
}

func fbActPageUp(f *fileBrowser, mods int) {
	to := max(f.active, 0)
	fbWalk(f, to-fbPageRows(f), mods)
}

func fbActPageDown(f *fileBrowser, mods int) {
	to := max(f.active, 0)
	fbWalk(f, to+fbPageRows(f), mods)
}

// fbSelectAll is file.select_all: every file (folders too when choosing
// one), or none.
func fbSelectAll(f *fileBrowser, on bool) {
	for i := 0; f.multiple && i < f.nvis; i++ {
		v := fbVisEntry(f, i)
		v.Sel = on && v.Kind != FBKindParent &&
			(f.mode == kit.FBModeDirectory || v.Kind == FBKindFile)
	}
	fbUpdateExec(f)
	fbInvalidate(f.list)
}

func fbActSelectAll(f *fileBrowser, mods int) {
	fbSelectAll(f, true)
}

func fbActDeselectAll(f *fileBrowser, mods int) {
	fbSelectAll(f, false)
}

// fbKeymapTable matches Ctrl and Alt exactly; Shift passes through.
var fbKeymapTable = []struct {
	keysym string
	mods   int
	fn     fbAction
}{
	{"Escape", 0, fbActCancel},
	{"BackSpace", 0, fbActParent},
	{"Up", kit.Alt, fbActParent},
	{"Left", kit.Alt, fbActBack},
	{"Right", kit.Alt, fbActForward},
	{"h", kit.Ctrl, fbActHidden},
	{"b", kit.Ctrl, fbActBookmark},
	{"r", 0, fbActRefresh},
	{"i", 0, fbActNewFolder},
	{"Delete", 0, fbActDelete},
	{"F2", 0, fbActRename},
	{"Return", kit.Ctrl, fbActRename},
	{"Return", 0, fbActActivate},
	{"KP_Enter", 0, fbActActivate},
	{"Up", 0, fbActUp},
	{"Down", 0, fbActDown},
	{"Home", 0, fbActHome},
	{"End", 0, fbActEnd},
	{"Prior", 0, fbActPageUp},
	{"Next", 0, fbActPageDown},
	{"a", 0, fbActSelectAll},
	{"a", kit.Alt, fbActDeselectAll},
}

// fbKeymap is fb_keymap: 1 when handled.
func fbKeymap(f *fileBrowser, e *kit.InputEvent) int {
	mods := e.Mods & (kit.Ctrl | kit.Alt)
	if f.confirm != "" && (!kit.KeysymIs(e.Keysym, "Delete") || fbFieldText(f) != f.armedName) {
		fbConfirmCancel(f)
		if kit.KeysymIs(e.Keysym, "Escape") {
			return 1
		}
	}

	for _, k := range fbKeymapTable {
		if mods == k.mods && kit.KeysymIs(e.Keysym, k.keysym) {
			k.fn(f, e.Mods)

			return 1
		}
	}

	return 0
}

// -- building the parts ------------------------------------------------

func fbPart(parent, child *kit.Node) *kit.Node {
	parent.Add(child)

	return child
}

func fbButton(f *fileBrowser, icon, text, tip string, cb func(*kit.Node)) *kit.Node {
	b := fbPart(f.self, controls.NewButton().BaseWidget())
	if icon != "" {
		b.Icon = kit.IconsLookup(icon)
	}
	b.Text = text
	b.Desc = tip
	b.OnClick = cb

	return b
}

func fbField(f *fileBrowser, t *kit.Node, tip string, cb func(*kit.Node)) *kit.Node {
	fbPart(f.self, t)
	t.Desc = tip
	t.OnChange = cb

	return t
}

func fbBuildHeader(f *fileBrowser) {
	f.bPrev = fbButton(f, "BACK", "", "Move to previous folder", func(*kit.Node) { fbGoBack(f) })
	f.bNext = fbButton(f, "FORWARD", "", "Move to next folder", func(*kit.Node) { fbGoForward(f) })
	f.bParent = fbButton(f, "FILE_PARENT", "", "Move to parent directory", func(*kit.Node) { fbGoParent(f) })
	f.bRefresh = fbButton(f, "FILE_REFRESH", "", "Refresh the file list", func(*kit.Node) { fbReload(f) })
	f.bNewDir = fbButton(f, "NEWFOLDER", "", "Create a new folder", func(*kit.Node) { fbNewFolder(f) })

	f.path = fbField(f, text.NewText().BaseWidget(), "Directory path", func(n *kit.Node) {
		fbNavigate(f, n.Text, true) // file_directory_enter_handle
	})
	f.searchF = fbField(f, text.NewSearch().BaseWidget(), "", func(n *kit.Node) {
		fbSearchSet(f, n.Text)
	})
	f.searchF.Placeholder = "Filter"
	f.searchF.Flags |= kit.NFLive

	f.bHidden = fbField(f, controls.NewToggle().BaseWidget(), "Show hidden dot files (Ctrl+H)", func(*kit.Node) {
		fbFilterSort(f)
	})
	f.bHidden.Icon = kit.IconsLookup("HIDE_ON")
	f.bHidden.IconOn = kit.IconsLookup("HIDE_OFF")
}

var fbCategoryTitles = [FBCatNum]string{"Volumes", "System", "Bookmarks", "Recent"}

func fbBuildSide(f *fileBrowser) {
	f.side = fbPart(f.self, kit.NewColumn().BaseWidget())
	rd := kit.RendererOf(f.side)
	f.side.Padding = int(fbMargin * float32(rd.Unit()))

	f.side.Spacing = int(0.2 * float32(rd.Unit()))
	for c := range FBCatNum {
		pn := fbPart(f.side, panel.NewPanel().BaseWidget())
		pn.Text = fbCategoryTitles[c]
		f.panels[c] = pn
		f.lists[c] = fbPlacesViewNew(f, FBCategory(c), pn.Body)
	}
}

func fbBuildExec(f *fileBrowser) {
	f.fname = fbField(f, text.NewText().BaseWidget(), "File name", func(n *kit.Node) {
		// file_filename_enter_handle: a folder name (or path) goes there
		if n.Text != "" {
			p := fbPathResolve(f.dir, n.Text)
			if fbPathIsDir(p) {
				n.Text = ""
				fbNavigate(f, p, true)

				return
			}
		}
		fbUpdateExec(f)
	})
	f.filterDD = fbField(f, menus.NewDropdown().BaseWidget(), "", func(*kit.Node) { fbFilterSort(f) })
	f.bCancel = fbButton(f, "", "Cancel", "", func(*kit.Node) { fbFinish(f, FBStateCancelled) })
	f.bExec = fbButton(f, "", "", "", func(*kit.Node) { fbSubmit(f) })
	f.bExec.Flags |= kit.NFActiveDefault // row.active_default_set(true)
}

// Destroy releases directory entries, places and dialog state.
func (w *Filebrowser) Destroy() {
	n := w.BaseWidget()
	f := fileBrowserOf(n)

	f.confirm = ""
	fbEntriesFree(f)
	fbPlacesFree(f)
	fbFiltersFree(f)
	f.historyFree()

	f.result = nil
	f.execLabel = ""
	w.state = nil
}

// -- layout and drawing ------------------------------------------------

// fbArrangeShown shows or hides a part from arrange (no relayout request).
func fbArrangeShown(rd *kit.Renderer, c *kit.Node, on bool, x, y, w, h int) {
	if on {
		c.Flags |= kit.NFVisible
	} else {
		c.Flags &^= kit.NFVisible
	}
	if on {
		kit.Arrange(c, x, y, w, h, rd)
	} else {
		kit.Arrange(c, x, y, 0, 0, rd)
	}
}

func fbNaturalAtLeast(rd *kit.Renderer, c *kit.Node, minimum int) int {
	w := kit.NaturalW(c, rd)

	return max(w, minimum)
}

// fbArrangeAligned is an aligned row (UI_block_align_begin): only the ends
// are rounded. Returns the end x.
func fbArrangeAligned(rd *kit.Renderer, row []*kit.Node, x, y, size int) int {
	for i := range row {
		switch {
		case len(row) == 1:
			row[i].Corners = kit.CnrAll
		case i == 0:
			row[i].Corners = kit.CnrTL | kit.CnrBL
		case i == len(row)-1:
			row[i].Corners = kit.CnrTR | kit.CnrBR
		default:
			row[i].Corners = 0
		}
		kit.Arrange(row[i], x+i*size, y, size, size, rd)
	}

	return x + len(row)*size
}

func fbBarH(rd *kit.Renderer) int {
	return kit.IRound(fbBarScale*float32(rd.Unit())) + 2*int(fbMargin*float32(rd.Unit()))
}

// fbArrangeHeader is FILEBROWSER_PT_directory_path.
func fbArrangeHeader(rd *kit.Renderer, f *fileBrowser, x, y, w int) {
	u := float32(rd.Unit())
	sp := int(fbSpace * u)
	margin := int(fbMargin * u)
	bh := kit.IRound(fbBarScale * u)

	by := y + margin
	searchW := min(int(fbSearchMaxW*u), max(int(fbSearchMinW*u), w/5))
	left := x + margin
	right := x + w - margin - bh

	f.rHeader = kit.R(x, y, w, fbBarH(rd))
	left = fbArrangeAligned(rd, []*kit.Node{f.bPrev, f.bNext, f.bParent, f.bRefresh}, left, by, bh) + sp
	left = fbArrangeAligned(rd, []*kit.Node{f.bNewDir}, left, by, bh) + sp

	fbArrangeAligned(rd, []*kit.Node{f.bHidden}, right, by, bh)
	right -= sp + searchW
	kit.Arrange(f.searchF, right, by, searchW, bh, rd)

	kit.Arrange(f.path, left, by, max(int(2*u), right-sp-left), bh, rd)
}

// fbArrangeExec is file_panel_execution_buttons_draw: Cancel then execute
// (Windows: swapped; Windows is deferred).
func fbArrangeExec(rd *kit.Renderer, f *fileBrowser, x, y, w int) {
	u := float32(rd.Unit())
	sp := int(fbSpace * u)
	margin := int(fbMargin * u)
	bh := kit.IRound(fbBarScale * u)

	by := y + margin
	execW := fbNaturalAtLeast(rd, f.bExec, int(fbButtonMinW*u))
	cancelW := fbNaturalAtLeast(rd, f.bCancel, int(fbButtonMinW*u))

	right := x + w - margin - execW
	f.rExec = kit.R(x, y, w, fbBarH(rd))
	kit.Arrange(f.bExec, right, by, execW, bh, rd)
	right -= sp + cancelW
	kit.Arrange(f.bCancel, right, by, cancelW, bh, rd)

	dw := min(fbNaturalAtLeast(rd, f.filterDD, int(fbFilterMinW*u)), max(int(fbFilterMinW*u), w/3))
	if len(f.filters) > 0 {
		right -= sp + dw
	}
	fbArrangeShown(rd, f.filterDD, len(f.filters) > 0, right, by, dw, bh)
	fbArrangeShown(rd, f.fname, f.mode != kit.FBModeDirectory, x+margin, by,
		max(int(2*u), right-sp-x-margin), bh)
}

// Arrange lays out the sidebar, listing and controls to fit the available width.
func (w *Filebrowser) Arrange(rd *kit.Renderer) {
	n := w.BaseWidget()
	f := fileBrowserOf(n)
	u := float32(rd.Unit())
	sideW := 0

	switch {
	case float32(n.W) >= fbSideAreaWide*u:
		sideW = int(fbSideW * u)
	case float32(n.W) >= fbSideAreaNarrow*u:
		sideW = int(fbSideWNarrow * u)
	}
	f.rSide = kit.R(n.X, n.Y, sideW, n.H)
	fbArrangeShown(rd, f.side, sideW > 0, n.X, n.Y, sideW, n.H)
	mx, mw := n.X+sideW, n.W-sideW
	fbArrangeHeader(rd, f, mx, n.Y, mw)
	fbArrangeExec(rd, f, mx, n.Y+n.H-fbBarH(rd), mw)
	kit.Arrange(f.list, mx, n.Y+fbBarH(rd), mw, max(0, n.H-2*fbBarH(rd)), rd)
}

// Draw paints the region backgrounds outside the file list.
func (w *Filebrowser) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	f := fileBrowserOf(n)
	header := kit.ColorOver(rd.Theme.FileHeader, rd.Theme.FileBack)
	rd.Fill(float32(f.rSide.Xmin), float32(f.rSide.Ymin), float32(f.rSide.W()), float32(f.rSide.H()),
		rd.Theme.RegionBg)
	rd.Fill(float32(f.rHeader.Xmin), float32(f.rHeader.Ymin), float32(f.rHeader.W()),
		float32(f.rHeader.H()), header)
	rd.Fill(float32(f.rExec.Xmin), float32(f.rExec.Ymin), float32(f.rExec.W()),
		float32(f.rExec.H()), header)
}

// Measure returns the pixel size of a 30 by 18 UI unit browser.
func (w *Filebrowser) Measure(rd *kit.Renderer) (int, int) {
	return fbNaturalW * rd.Unit(), fbNaturalH * rd.Unit()
}

// -- properties --------------------------------------------------------

// fbApplyFile is the "file" property: a name, or a path whose folder becomes
// the directory (Tk's initialfile).
func fbApplyFile(f *fileBrowser, v string) {
	i := len(v)
	for i > 0 && !fbOSIsSep(v[i-1]) {
		i--
	}
	name := v[i:]
	if i > 0 {
		dir := v[:i-1]
		if dir == "" {
			dir = string(fbOSSep())
		}
		fbNavigate(f, dir, false)
	}
	if f.fname != nil {
		f.fname.Text = name
		fbInvalidate(f.fname)
	}
	fbUpdateExec(f)
}

// SetStr applies browser text properties including directory and filename.
func (w *Filebrowser) SetStr(key, v string) bool {
	n := w.BaseWidget()
	f := fileBrowserOf(n)

	switch key {
	case "dir", "directory":
		fbNavigate(f, v, false)
	case "file", "filename":
		fbApplyFile(f, v)
	case "button":
		f.execLabel = v
		fbUpdateExec(f)
	case "search":
		if f.searchF != nil {
			f.searchF.Text = v
			fbSearchSet(f, v)
			fbInvalidate(f.searchF)
		}
	case "bookmarks_file":
		f.bookmarksPath = v
		_ = fbReadBookmarks(f)
	default:
		return false
	}
	kit.Relayout(n)
	kit.Invalidate(n)

	return true
}

func fbGetStr(n *kit.Node, key string) (string, bool) {
	f := fileBrowserOf(n)

	switch key {
	case "dir", "directory":
		return f.dir, true
	case "file", "filename":
		if f.fname != nil {
			return f.fname.Text, true
		}

		return "", true
	case "path":
		if len(f.result) > 0 {
			return f.result[0], true
		}

		return "", true
	case "search":
		return f.search, true
	case "bookmarks_file":
		return f.bookmarksPath, true
	}

	return "", false
}

// SetStrs replaces the filters and reapplies them to the listing.
func (w *Filebrowser) SetStrs(key string, v []string) bool {
	n := w.BaseWidget()
	if key != "filters" {
		return false
	}
	fbFiltersSet(fileBrowserOf(n), v)
	fbFilterSort(fileBrowserOf(n))
	kit.Relayout(n)
	kit.Invalidate(n)

	return true
}

// GetStrs returns the stored result paths without copying them.
func (w *Filebrowser) GetStrs(key string) ([]string, bool) {
	n := w.BaseWidget()
	if key == "result" {
		return fileBrowserOf(n).result, true
	}

	return nil, false
}

// fbSetListingNum is the settings that re-filter the list after they change.
func fbSetListingNum(f *fileBrowser, key string, v float64) bool {
	switch key {
	case "hidden", "show_hidden":
		if f.bHidden != nil {
			f.bHidden.Value = kit.Btof(v != 0)
			kit.Invalidate(f.bHidden)
		}
	case "filter":
		if f.filterDD != nil {
			f.filterDD.Value = float64(kit.ClampI(int(v), 0, max(0, len(f.filters)-1)))
			kit.Invalidate(f.filterDD)
		}
	case "sort":
		f.sort = FBSort(kit.ClampI(int(v), int(FBSortAlpha), int(FBSortSize)))
	case "invert":
		f.invert = v != 0
	case "mode":
		f.mode = kit.FBMode(kit.ClampI(int(v), int(kit.FBModeOpen), int(kit.FBModeDirectory)))
		fbUpdateExec(f)
		kit.Relayout(f.self)
	default:
		return false
	}
	fbFilterSort(f)

	return true
}

// SetNum changes listing options or dispatches a dialog action.
func (w *Filebrowser) SetNum(key string, v float64) bool {
	n := w.BaseWidget()
	f := fileBrowserOf(n)
	if fbSetListingNum(f, key, v) {
		return true
	}

	switch key {
	case "multiple":
		f.multiple = v != 0
	case "state":
		switch {
		case v > 0:
			f.state = FBStateChosen
		case v < 0:
			f.state = FBStateCancelled
		default:
			f.state = FBStateBrowsing
		}
	case "refresh":
		fbReload(f)
	case "execute":
		fbSubmit(f)
	case "cancel":
		fbFinish(f, FBStateCancelled)
	default:
		return false
	}

	return true
}

// GetNum reads listing options, dialog state and dimensions.
func (w *Filebrowser) GetNum(key string) (float64, bool) {
	n := w.BaseWidget()
	f := fileBrowserOf(n)

	switch key {
	case "mode":
		return float64(f.mode), true
	case "multiple":
		return kit.Btof(f.multiple), true
	case "hidden", "show_hidden":
		return kit.Btof(fbShowHidden(f)), true
	case "filter":
		return float64(fbFilterIndex(f)), true
	case "sort":
		return float64(f.sort), true
	case "invert":
		return kit.Btof(f.invert), true
	case "state":
		return float64(f.state), true
	case "count":
		return float64(f.nvis), true // listed entries, ".." included
	case "selected":
		count, _ := fbCountSelected(f, false)

		return float64(count), true
	case "dialog_width":
		return float64(fbDialogW * kit.RendererOf(n).Unit()), true
	case "dialog_height":
		return float64(fbDialogH * kit.RendererOf(n).Unit()), true
	}

	return 0, false
}

// -- navigation and history --------------------------------------------

func fbHistoryPush(stack []string, dir string) []string {
	if len(stack) == fbHistoryMax {
		stack = stack[1:]
	}

	return append(stack, dir)
}

func (f *fileBrowser) historyFree() {
	f.back = nil
	f.fwd = nil
}

// fbHistoryStep is file.previous / file.next: pop one stack, push the
// current folder on the other.
func fbHistoryStep(f *fileBrowser, from, to *[]string) {
	if len(*from) == 0 {
		return
	}
	*to = fbHistoryPush(*to, f.dir)
	d := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	fbNavigate(f, d, false)
}

func fbGoBack(f *fileBrowser) {
	fbHistoryStep(f, &f.back, &f.fwd)
}

func fbGoForward(f *fileBrowser) {
	fbHistoryStep(f, &f.fwd, &f.back)
}

func fbUpdateParts(f *fileBrowser) {
	if f.path != nil {
		f.path.Text = f.dir
		kit.Invalidate(f.path)
	}
	f.bPrev.SetEnabled(len(f.back) > 0)
	f.bNext.SetEnabled(len(f.fwd) > 0)
	f.bParent.SetEnabled(!fbOSPathIsRoot(f.dir))
	fbInvalidate(f.side)
	fbUpdateExec(f)
}

// fbNavigate is ED_file_change_dir / folder_history.
func fbNavigate(f *fileBrowser, dirIn string, history bool) {
	dir := dirIn
	if dir == "" {
		dir = "."
	}
	dir = fbPathNormalize(dir)
	f.confirm = ""
	dir = fbPathSlashEnsure(dir)
	if !fbPathIsDir(dir) { // keep the current folder
		if f.path != nil {
			f.path.Text = f.dir
			kit.Invalidate(f.path)
		}

		return
	}
	if history && f.dir != "" && dir != f.dir {
		f.back = fbHistoryPush(f.back, f.dir)
		f.fwd = nil
	}
	f.dir = dir
	fbReadDir(f)
	f.active = -1
	f.anchor = -1
	fbFilterSort(f)
	if f.list != nil {
		f.list.Scroll = 0
		f.list.Hot = -1
	}
	fbUpdateParts(f)
	kit.Emit(f.self, kit.EvChange, nil, 0, 0)
}

func fbGoParent(f *fileBrowser) {
	if p, ok := fbPathParent(f.dir); ok {
		fbNavigate(f, p, true)
	}
}

func fbReload(f *fileBrowser) {
	active, anchor := fbRowName(f, f.active), fbRowName(f, f.anchor)
	fbReadDir(f)
	fbFilterSortKeep(f, active, anchor)
}

// -- new folder, rename, delete ----------------------------------------

func fbSelectByName(f *fileBrowser, name string) {
	for k := range f.nvis {
		if fbVisEntry(f, k).Name == name {
			fbClickSelect(f, k, 0)
			fbListSee(f.list, k)

			return
		}
	}
}

// fbNewFolder is file.directory_new: "untitled", "untitled.001", ...
func fbNewFolder(f *fileBrowser) {
	name := "untitled"

	p := fbPathJoin(f.dir, name)
	for i := 1; fbPathExists(p) && i < 1000; i++ {
		name = fmt.Sprintf("untitled.%03d", i)
		p = fbPathJoin(f.dir, name)
	}
	if !fbOSMkdir(p) {
		f.err = "Could not create new folder"
		fbInvalidate(f.list)

		return
	}
	fbReload(f)
	fbSelectByName(f, name)
	fbRenameBegin(f, f.active)
}

// fbRename is renamebutton_cb: refuse separators and names that exist.
func fbRename(f *fileBrowser, i int, nameIn string) bool {
	e := fbVisEntry(f, i)
	name := fbRenameName(nameIn)
	if e == nil || name == e.Name {
		return false
	}
	from := fbPathJoin(f.dir, e.Name)
	to := fbPathJoin(f.dir, name)
	invalid := name == "" || name == "." || name == ".." || strings.IndexByte(name, fbOSSep()) >= 0
	if invalid || fbRenameTo(from, to) != nil {
		f.err = fmt.Sprintf("Could not rename \"%s\"", e.Name)
		fbInvalidate(f.list)

		return false
	}
	fbReload(f)
	fbSelectByName(f, name)

	return true
}

// fbRenameTo renames without replacing; only a case-only rename of one entry may target an existing name.
func fbRenameTo(from, to string) error {
	if fbCaseOnlyRename(from, to) {
		return os.Rename(from, to)
	}

	return fbRenameNoReplace(from, to)
}

// fbCaseOnlyRename is whether to names the same directory entry as from, differing only in case.
func fbCaseOnlyRename(from, to string) bool {
	if from == to || filepath.Dir(from) != filepath.Dir(to) ||
		!strings.EqualFold(filepath.Base(from), filepath.Base(to)) {
		return false
	}
	sa, errA := os.Lstat(from)
	sb, errB := os.Lstat(to)
	if errA != nil || errB != nil || !os.SameFile(sa, sb) {
		return false
	}
	// two listed names are hard links, not one case-insensitive entry
	ents, err := os.ReadDir(filepath.Dir(from))
	if err != nil {
		return false
	}

	var hasFrom, hasTo bool
	for _, e := range ents {
		hasFrom = hasFrom || e.Name() == filepath.Base(from)
		hasTo = hasTo || e.Name() == filepath.Base(to)
	}

	return !hasFrom || !hasTo
}

// fbErrReason is the OS reason of an error, without the operation and path.
func fbErrReason(err error) string {
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		return pe.Err.Error()
	}

	return err.Error()
}

// fbDelete is a Go addition: the first call arms a confirmation, a second
// call on the same entry removes it (the link itself for symlinks).
func fbDelete(f *fileBrowser, i int) bool {
	e := fbVisEntry(f, i)
	if e == nil || e.Kind == FBKindParent {
		return false
	}
	p := fbPathJoin(f.dir, e.Name)
	if f.confirm != p {
		f.confirm = p
		f.armedName = fbFieldText(f)
		f.err = ""
		fbInvalidate(f.list)

		return false
	}
	f.confirm = ""
	if err := os.Remove(p); err != nil {
		f.err = fmt.Sprintf("Could not delete \"%s\": %s", e.Name, fbErrReason(err))
		fbInvalidate(f.list)

		return false
	}
	fbReload(f)

	return true
}

func fbFieldText(f *fileBrowser) string {
	if f.fname == nil {
		return ""
	}

	return f.fname.Text
}

// fbConfirmCancel drops an armed delete.
func fbConfirmCancel(f *fileBrowser) {
	if f.confirm != "" {
		f.confirm = ""
		fbInvalidate(f.list)
	}
}

// fbConfirmText is the status line of an armed delete.
func fbConfirmText(f *fileBrowser) string {
	if f.confirm == "" {
		return ""
	}

	return fmt.Sprintf("Press Delete again to permanently delete \"%s\" (Esc cancels)", fbPathBasename(f.confirm))
}

// -- execute and cancel ------------------------------------------------

// fbUpdateExec is file_draw_check_exists: "Overwrite" when saving over a file.
func fbUpdateExec(f *fileBrowser) {
	labels := [...]string{"Open", "Save", "Accept"}
	typed := ""
	if f.fname != nil {
		typed = f.fname.Text
	}
	p := fbPathResolve(f.dir, typed)
	overwrite := f.mode == kit.FBModeSave && typed != "" && fbPathExists(p) && !fbPathIsDir(p)
	label := labels[f.mode]
	if overwrite {
		label = "Overwrite"
	} else if f.execLabel != "" {
		label = f.execLabel
	}
	if f.bExec != nil && f.bExec.Text != label {
		f.bExec.Text = label
		kit.Relayout(f.bExec)
	}
	fbInvalidate(f.bExec)
}

// fbFinish is fb_finish.
func fbFinish(f *fileBrowser, state FBState) {
	f.state = state
	if state == FBStateChosen {
		fbAddRecent(f, f.dir)
		fbSaveBookmarks(f)
	}
	kit.Emit(f.self, kit.EvSubmit, nil, float64(state), 0)
}

func fbChoose(f *fileBrowser, paths []string) {
	f.result = append([]string(nil), paths...)
	fbFinish(f, FBStateChosen)
}

// fbSubmitDirectory: a single selected folder is the answer, else the
// current one.
func fbSubmitDirectory(f *fileBrowser) {
	p := f.dir
	if count, last := fbCountSelected(f, false); count == 1 {
		p = fbPathJoin(f.dir, fbVisEntry(f, last).Name)
	}
	fbChoose(f, []string{fbPathStripSlash(p)})
}

// fbSubmitSelection is several selected files ("multiple").
func fbSubmitSelection(f *fileBrowser) bool {
	n, _ := fbCountSelected(f, true)
	if f.mode != kit.FBModeOpen || !f.multiple || n < 2 {
		return false
	}
	v := make([]string, 0, n)

	for i := range f.nvis {
		e := fbVisEntry(f, i)
		if e.Sel && e.Kind == FBKindFile {
			v = append(v, fbPathJoin(f.dir, e.Name))
		}
	}
	fbChoose(f, v)

	return true
}

// fbSubmit is file_exec / FILE_OT_execute.
func fbSubmit(f *fileBrowser) {
	f.result = nil
	if f.mode == kit.FBModeDirectory {
		fbSubmitDirectory(f)

		return
	}
	typed := ""
	if f.fname != nil {
		typed = f.fname.Text
	}
	p := fbPathResolve(f.dir, typed)
	if typed != "" && fbPathIsDir(p) { // a typed folder: go there
		f.fname.Text = ""
		fbNavigate(f, p, true)

		return
	}
	if fbSubmitSelection(f) {
		return
	}
	if typed == "" { // no name: a selected folder opens
		a := fbVisEntry(f, f.active)
		if a != nil && a.Sel && a.Kind != FBKindFile {
			fbOpenEntry(f, f.active)
		}

		return
	}
	if f.mode == kit.FBModeOpen && !fbPathExists(p) {
		f.err = fmt.Sprintf("File not found: %s", typed)
		fbInvalidate(f.list)

		return
	}
	fbChoose(f, []string{p})
}

// fbOpenEntry: double click; folders open, files execute.
func fbOpenEntry(f *fileBrowser, i int) {
	e := fbVisEntry(f, i)
	if e == nil || e.Kind == FBKindFile {
		fbSubmit(f)

		return
	}
	p := f.dir
	if e.Kind == FBKindParent {
		if parent, ok := fbPathParent(p); ok {
			p = parent
		}
	} else {
		p = fbPathJoin(f.dir, e.Name)
	}
	fbNavigate(f, p, true)
}

// fbActivate is Return: a selected folder opens, else execute.
func fbActivate(f *fileBrowser) {
	a := fbVisEntry(f, f.active)
	if a != nil && a.Sel && a.Kind != FBKindFile && f.mode != kit.FBModeDirectory {
		fbOpenEntry(f, f.active)
	} else {
		fbSubmit(f)
	}
}

// -- the node ----------------------------------------------------------

// Key dispatches browser navigation and selection shortcuts.
func (w *Filebrowser) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()

	return fbKeymap(fileBrowserOf(n), e)
}

var (
	_ kit.NumProperty     = (*Filebrowser)(nil)
	_ kit.StrProperty     = (*Filebrowser)(nil)
	_ kit.StringsProperty = (*Filebrowser)(nil)
)

// GetStr reads browser text properties including directory and filename.
func (w *Filebrowser) GetStr(k string) (string, bool) {
	n := w.BaseWidget()

	return fbGetStr(n, k)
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
	fb := NewFilebrowser().BaseWidget()
	if fb == nil {
		return nil, -1, kit.ErrNoHost
	}
	kit.SetPropNum(fb, "mode", float64(mode))
	kit.SetPropNum(fb, "multiple", kit.Btof(multiple))
	if len(filters) > 0 {
		kit.SetPropStrs(fb, "filters", filters)
	}
	if dir != "" {
		kit.SetPropStr(fb, "dir", dir)
	}
	if file != "" {
		kit.SetPropStr(fb, "file", file)
	}
	f := fileBrowserOf(fb)
	ctx := kit.NewContext(fb)
	ctx.ContextMenuOpener = menus.OpenMenu
	t := title
	if t == "" {
		t = fbDialogTitles[f.mode] // the clamped mode, as the C reads FB(fb)->mode
	}
	w := int(kit.GetPropNum(fb, "dialog_width"))
	h := int(kit.GetPropNum(fb, "dialog_height"))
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
	if f.state == FBStateChosen {
		count = len(f.result)
	}
	var paths []string
	if count > 0 {
		paths = append([]string(nil), f.result...)
	}
	fbCloseDialog(win)
	fb.Free()
	ctx.Free()

	return paths, count, nil
}

func fbRunDialog(hostWin kit.HostWindow, ctx *kit.Context, f *fileBrowser) {
	hostWin.Show()

	for hostWin.IsOpen() && f.state == FBStateBrowsing && hostWin.Pump() != 0 {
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
