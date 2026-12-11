// The file browser: Blender's File Browser composite, its keymap, properties,
// file operations and the blocking dialog. Port of upstream
// kit/intern/kit_filebrowser.c and kit_fileops.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"errors"
	"fmt"
	"github.com/emad-elsaid/bui-go/kit"
	"io/fs"
	"os"
	"strings"
	"time"
)

// Browser modes, states, entry kinds and sort orders (FB_*).
type FBState int

const (
	FBStateCancelled FBState = -1
	FBStateBrowsing  FBState = 0
	FBStateChosen    FBState = 1
)

type FBKind int

const (
	FBKindFile FBKind = iota
	FBKindDir
	FBKindParent
)

type FBSort int

const (
	FBSortAlpha FBSort = iota
	FBSortTime
	FBSortSize
)

// The tools-region categories, in panel order (FSMenuCategory).
type FBCategory int

const (
	FBCatVolumes FBCategory = iota
	FBCatSystem
	FBCatBookmarks
	FBCatRecent
)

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

// fileBrowser is FBData: the browser and its list both keep it in Ext.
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

func fileBrowserOf(n *kit.Node) *fileBrowser { return n.Ext.(*fileBrowser) }

// -- keymap ------------------------------------------------------------

type fbAction func(f *fileBrowser, mods int)

func fbActCancel(f *fileBrowser, mods int)    { fbFinish(f, FBStateCancelled) }
func fbActParent(f *fileBrowser, mods int)    { fbGoParent(f) }
func fbActBack(f *fileBrowser, mods int)      { fbGoBack(f) }
func fbActForward(f *fileBrowser, mods int)   { fbGoForward(f) }
func fbActDelete(f *fileBrowser, mods int)    { fbDelete(f, f.active) }
func fbActRefresh(f *fileBrowser, mods int)   { fbRefresh(f) }
func fbActNewFolder(f *fileBrowser, mods int) { fbNewFolder(f) }
func fbActRename(f *fileBrowser, mods int)    { fbRenameBegin(f, f.active) }
func fbActActivate(f *fileBrowser, mods int)  { fbActivate(f) }
func fbActBookmark(f *fileBrowser, mods int)  { fbBookmarkDir(f) }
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

func fbActHome(f *fileBrowser, mods int) { fbWalk(f, 0, mods) }
func fbActEnd(f *fileBrowser, mods int)  { fbWalk(f, f.nvis-1, mods) }

func fbPageRows(f *fileBrowser) int {
	return max(1, fbListPageRows(f.list)-1)
}

func fbActPageUp(f *fileBrowser, mods int) {
	to := 0
	if f.active >= 0 {
		to = f.active
	}
	fbWalk(f, to-fbPageRows(f), mods)
}

func fbActPageDown(f *fileBrowser, mods int) {
	to := 0
	if f.active >= 0 {
		to = f.active
	}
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

func fbActSelectAll(f *fileBrowser, mods int)   { fbSelectAll(f, true) }
func fbActDeselectAll(f *fileBrowser, mods int) { fbSelectAll(f, false) }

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

func fbPart(parent *kit.Node, cls *kit.Class) *kit.Node {
	c := kit.NewNodeOfClass(cls)
	parent.Add(c)
	return c
}

func fbButton(f *fileBrowser, icon, text, tip string, cb func(*kit.Node)) *kit.Node {
	b := fbPart(f.self, kit.ClassFind("button"))
	if icon != "" {
		b.Icon = kit.IconsLookup(icon)
	}
	b.Text = text
	b.Desc = tip
	b.OnClick = cb
	return b
}

func fbField(f *fileBrowser, cls *kit.Class, tip string, cb func(*kit.Node)) *kit.Node {
	t := fbPart(f.self, cls)
	t.Desc = tip
	t.OnChange = cb
	return t
}

func fbBuildHeader(f *fileBrowser) {
	f.bPrev = fbButton(f, "BACK", "", "Move to previous folder", func(*kit.Node) { fbGoBack(f) })
	f.bNext = fbButton(f, "FORWARD", "", "Move to next folder", func(*kit.Node) { fbGoForward(f) })
	f.bParent = fbButton(f, "FILE_PARENT", "", "Move to parent directory", func(*kit.Node) { fbGoParent(f) })
	f.bRefresh = fbButton(f, "FILE_REFRESH", "", "Refresh the file list", func(*kit.Node) { fbRefresh(f) })
	f.bNewDir = fbButton(f, "NEWFOLDER", "", "Create a new folder", func(*kit.Node) { fbNewFolder(f) })
	f.path = fbField(f, kit.ClassFind("text"), "Directory path", func(n *kit.Node) {
		fbNavigate(f, n.Text, true) // file_directory_enter_handle
	})
	f.searchF = fbField(f, kit.ClassFind("search"), "", func(n *kit.Node) {
		fbSearchSet(f, n.Text)
	})
	f.searchF.Placeholder = "Filter"
	f.searchF.Flags |= kit.NFLive
	f.bHidden = fbField(f, kit.ClassFind("toggle"), "Show hidden dot files (Ctrl+H)", func(*kit.Node) {
		fbFilterSort(f)
	})
	f.bHidden.Icon = kit.IconsLookup("HIDE_ON")
	f.bHidden.IconOn = kit.IconsLookup("HIDE_OFF")
}

var fbCategoryTitles = [FBCatNum]string{"Volumes", "System", "Bookmarks", "Recent"}

func fbBuildSide(f *fileBrowser) {
	f.side = fbPart(f.self, kit.ColumnClass())
	f.side.Padding = int(fbMargin * float32(kit.Unit()))
	f.side.Spacing = int(0.2 * float32(kit.Unit()))
	for c := 0; c < FBCatNum; c++ {
		pn := fbPart(f.side, kit.ClassFind("panel"))
		pn.Text = fbCategoryTitles[c]
		f.panels[c] = pn
		f.lists[c] = fbPlacesViewNew(f, FBCategory(c), pn.Body)
	}
}

func fbBuildExec(f *fileBrowser) {
	f.fname = fbField(f, kit.ClassFind("text"), "File name", func(n *kit.Node) {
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
	f.filterDD = fbField(f, kit.ClassFind("dropdown"), "", func(*kit.Node) { fbFilterSort(f) })
	f.bCancel = fbButton(f, "", "Cancel", "", func(*kit.Node) { fbFinish(f, FBStateCancelled) })
	f.bExec = fbButton(f, "", "", "", func(*kit.Node) { fbExecute(f) })
	f.bExec.Flags |= kit.NFActiveDefault // row.active_default_set(true)
}

func fbInit(n *kit.Node) {
	f := &fileBrowser{self: n, active: -1, anchor: -1}
	n.Ext = f
	fbBuildHeader(f)
	fbBuildSide(f)
	f.list = fbPart(n, fbListClass)
	f.list.Ext = f
	f.list.Hot = -1
	f.list.RenameRow = -1
	fbBuildExec(f)
	fbPlacesRead(f)
	fbNavigate(f, ".", false)
}

func fbFree(n *kit.Node) {
	f := fileBrowserOf(n)
	f.confirm = ""
	fbEntriesFree(f)
	fbPlacesFree(f)
	fbFiltersFree(f)
	f.historyFree()
	f.result = nil
	f.execLabel = ""
	n.Ext = nil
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

func fbNaturalAtLeast(rd *kit.Renderer, c *kit.Node, min int) int {
	w := kit.NaturalW(c, rd)
	return max(w, min)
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

func fbBarH() int {
	return kit.IRound(fbBarScale*float32(kit.Unit())) + 2*int(fbMargin*float32(kit.Unit()))
}

// fbArrangeHeader is FILEBROWSER_PT_directory_path.
func fbArrangeHeader(rd *kit.Renderer, f *fileBrowser, x, y, w int) {
	u := float32(kit.Unit())
	sp := int(fbSpace * u)
	margin := int(fbMargin * u)
	bh := kit.IRound(fbBarScale * u)
	by := y + margin
	searchW := min(int(fbSearchMaxW*u), max(int(fbSearchMinW*u), w/5))
	left := x + margin
	right := x + w - margin - bh
	f.rHeader = kit.R(x, y, w, fbBarH())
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
	u := float32(kit.Unit())
	sp := int(fbSpace * u)
	margin := int(fbMargin * u)
	bh := kit.IRound(fbBarScale * u)
	by := y + margin
	execW := fbNaturalAtLeast(rd, f.bExec, int(fbButtonMinW*u))
	cancelW := fbNaturalAtLeast(rd, f.bCancel, int(fbButtonMinW*u))
	first, second := f.bExec, f.bCancel
	firstW, secondW := execW, cancelW
	right := x + w - margin - execW
	f.rExec = kit.R(x, y, w, fbBarH())
	kit.Arrange(first, right, by, firstW, bh, rd)
	right -= sp + secondW
	kit.Arrange(second, right, by, secondW, bh, rd)
	dw := min(fbNaturalAtLeast(rd, f.filterDD, int(fbFilterMinW*u)), max(int(fbFilterMinW*u), w/3))
	if len(f.filters) > 0 {
		right -= sp + dw
	}
	fbArrangeShown(rd, f.filterDD, len(f.filters) > 0, right, by, dw, bh)
	fbArrangeShown(rd, f.fname, f.mode != kit.FBModeDirectory, x+margin, by,
		max(int(2*u), right-sp-x-margin), bh)
}

func fbArrange(rd *kit.Renderer, n *kit.Node) {
	f := fileBrowserOf(n)
	u := float32(kit.Unit())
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
	fbArrangeExec(rd, f, mx, n.Y+n.H-fbBarH(), mw)
	kit.Arrange(f.list, mx, n.Y+fbBarH(), mw, max(0, n.H-2*fbBarH()), rd)
}

// fbDraw: the region backgrounds; the main region draws itself.
func fbDraw(rd *kit.Renderer, n *kit.Node) {
	f := fileBrowserOf(n)
	header := kit.ColorOver(rd.Theme.FileHeader, rd.Theme.FileBack)
	rd.Fill(float32(f.rSide.Xmin), float32(f.rSide.Ymin), float32(f.rSide.W()), float32(f.rSide.H()),
		rd.Theme.RegionBg)
	rd.Fill(float32(f.rHeader.Xmin), float32(f.rHeader.Ymin), float32(f.rHeader.W()),
		float32(f.rHeader.H()), header)
	rd.Fill(float32(f.rExec.Xmin), float32(f.rExec.Ymin), float32(f.rExec.W()),
		float32(f.rExec.H()), header)
}

func fbMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return fbNaturalW * kit.Unit(), fbNaturalH * kit.Unit()
}

// -- properties --------------------------------------------------------

// fbSetFile is the "file" property: a name, or a path whose folder becomes
// the directory (Tk's initialfile).
func fbSetFile(f *fileBrowser, v string) {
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

func fbSetStr(n *kit.Node, key, v string) bool {
	f := fileBrowserOf(n)
	switch key {
	case "dir", "directory":
		fbNavigate(f, v, false)
	case "file", "filename":
		fbSetFile(f, v)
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
		fbReadBookmarks(f)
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

func fbSetStrs(n *kit.Node, key string, v []string) bool {
	if key != "filters" {
		return false
	}
	fbFiltersSet(fileBrowserOf(n), v)
	fbFilterSort(fileBrowserOf(n))
	kit.Relayout(n)
	kit.Invalidate(n)
	return true
}

func fbGetStrs(n *kit.Node, key string) ([]string, bool) {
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

func fbSetNum(n *kit.Node, key string, v float64) bool {
	f := fileBrowserOf(n)
	if fbSetListingNum(f, key, v) {
		return true
	}
	switch key {
	case "multiple":
		f.multiple = v != 0
	case "state":
		if v > 0 {
			f.state = FBStateChosen
		} else if v < 0 {
			f.state = FBStateCancelled
		} else {
			f.state = FBStateBrowsing
		}
	case "refresh":
		fbRefresh(f)
	case "execute":
		fbExecute(f)
	case "cancel":
		fbFinish(f, FBStateCancelled)
	default:
		return false
	}
	return true
}

func fbGetNum(n *kit.Node, key string) (float64, bool) {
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
		return float64(fbCountSelected(f, false, nil)), true
	case "dialog_width":
		return float64(fbDialogW * kit.Unit()), true
	case "dialog_height":
		return float64(fbDialogH * kit.Unit()), true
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

func fbGoBack(f *fileBrowser)    { fbHistoryStep(f, &f.back, &f.fwd) }
func fbGoForward(f *fileBrowser) { fbHistoryStep(f, &f.fwd, &f.back) }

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

func fbRefresh(f *fileBrowser) {
	fbReadDir(f)
	fbFilterSort(f)
}

// -- new folder, rename, delete ----------------------------------------

func fbSelectByName(f *fileBrowser, name string) {
	for k := 0; k < f.nvis; k++ {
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
	fbRefresh(f)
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
	if name == "" || name == "." || name == ".." || strings.IndexByte(name, fbOSSep()) >= 0 ||
		fbRenameTo(from, to) != nil {
		f.err = fmt.Sprintf("Could not rename \"%s\"", e.Name)
		fbInvalidate(f.list)
		return false
	}
	fbRefresh(f)
	fbSelectByName(f, name)
	return true
}

// fbRenameTo renames without replacing; a case-only rename is the same file.
func fbRenameTo(from, to string) error {
	if fbSameFile(from, to) {
		return os.Rename(from, to)
	}
	return fbRenameNoReplace(from, to)
}

// fbSameFile is whether two paths are one file (a case-only rename).
func fbSameFile(a, b string) bool {
	sa, errA := os.Stat(a)
	sb, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(sa, sb)
}

// fbErrReason is the OS reason of an error, without the operation and path.
func fbErrReason(err error) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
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
	fbRefresh(f)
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

// fbExecuteDirectory: a single selected folder is the answer, else the
// current one.
func fbExecuteDirectory(f *fileBrowser) {
	last := -1
	p := f.dir
	if fbCountSelected(f, false, &last) == 1 {
		p = fbPathJoin(f.dir, fbVisEntry(f, last).Name)
	}
	fbChoose(f, []string{fbPathStripSlash(p)})
}

// fbExecuteSelection is several selected files ("multiple").
func fbExecuteSelection(f *fileBrowser) bool {
	n := fbCountSelected(f, true, nil)
	if f.mode != kit.FBModeOpen || !f.multiple || n < 2 {
		return false
	}
	v := make([]string, 0, n)
	for i := 0; i < f.nvis; i++ {
		e := fbVisEntry(f, i)
		if e.Sel && e.Kind == FBKindFile {
			v = append(v, fbPathJoin(f.dir, e.Name))
		}
	}
	fbChoose(f, v)
	return true
}

// fbExecute is file_exec / FILE_OT_execute.
func fbExecute(f *fileBrowser) {
	f.result = nil
	if f.mode == kit.FBModeDirectory {
		fbExecuteDirectory(f)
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
	if fbExecuteSelection(f) {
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
		fbExecute(f)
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
		fbExecute(f)
	}
}

// -- the node ----------------------------------------------------------

func fbKey(n *kit.Node, e *kit.InputEvent) int { return fbKeymap(fileBrowserOf(n), e) }

// fbFileBrowserBehaviour is the file browser class.
type fbFileBrowserBehaviour struct{}

func (fbFileBrowserBehaviour) ClassName() string { return "filebrowser" }
func (fbFileBrowserBehaviour) Init(n *kit.Node)  { fbInit(n) }
func (fbFileBrowserBehaviour) Free(n *kit.Node)  { fbFree(n) }
func (fbFileBrowserBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return fbMeasure(rd, n)
}
func (fbFileBrowserBehaviour) Arrange(rd *kit.Renderer, n *kit.Node)  { fbArrange(rd, n) }
func (fbFileBrowserBehaviour) Draw(rd *kit.Renderer, n *kit.Node)     { fbDraw(rd, n) }
func (fbFileBrowserBehaviour) Key(n *kit.Node, e *kit.InputEvent) int { return fbKey(n, e) }
func (fbFileBrowserBehaviour) SetNum(n *kit.Node, key string, v float64) bool {
	return fbSetNum(n, key, v)
}
func (fbFileBrowserBehaviour) GetNum(n *kit.Node, key string) (float64, bool) {
	return fbGetNum(n, key)
}
func (fbFileBrowserBehaviour) SetStr(n *kit.Node, key, v string) bool { return fbSetStr(n, key, v) }
func (fbFileBrowserBehaviour) GetStr(n *kit.Node, key string) (string, bool) {
	return fbGetStr(n, key)
}
func (fbFileBrowserBehaviour) SetStrs(n *kit.Node, key string, v []string) bool {
	return fbSetStrs(n, key, v)
}
func (fbFileBrowserBehaviour) GetStrs(n *kit.Node, key string) ([]string, bool) {
	return fbGetStrs(n, key)
}

var fbFileBrowserClass = kit.NewClass(fbFileBrowserBehaviour{}, kit.ClassMeta{
	Name: "filebrowser", A11yRole: kit.RoleGroup, Flags: kit.ClsInteractive,
})

func init() {
	kit.RegisterClass(fbFileBrowserClass)
	kit.RegisterClass(fbListClass)
	kit.RegisterClass(fbPlacesClass)
}

// -- the blocking dialog (WM_event_add_fileselect as a temp window) ----

var fbDialogTitles = [...]string{"Open", "Save As", "Select Folder"}

func init() { kit.Picker = kit.FilePickerFunc(FileDialog) }

// FileDialog is BK_file_dialog: run a browser in its own window until it is
// answered. count is -1 when no window host exists, 0 cancelled, or the
// number of chosen paths.
func FileDialog(title string, mode kit.FBMode, dir, file string, filters []string, multiple bool) ([]string, int, error) {
	if !kit.Supported() {
		return nil, -1, kit.ErrNoHost
	}
	fb := kit.NewNode("filebrowser")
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
	t := title
	if t == "" {
		t = fbDialogTitles[f.mode] // the clamped mode, as the C reads FB(fb)->mode
	}
	w := int(kit.GetPropNum(fb, "dialog_width"))
	h := int(kit.GetPropNum(fb, "dialog_height"))
	win, err := kit.NewWindow(t, ctx, w, h)
	if err != nil {
		ctx.Free()
		fb.Free()
		return nil, -1, err
	}
	var hostWin kit.HostWindow = win
	hostWin.Show()
	for hostWin.IsOpen() && f.state == FBStateBrowsing && hostWin.Pump() != 0 {
		if !ctx.NeedsRender() {
			time.Sleep(4 * time.Millisecond)
		}
	}
	count := 0
	if f.state == FBStateChosen {
		count = len(f.result)
	}
	var paths []string
	if count > 0 {
		paths = append([]string(nil), f.result...)
	}
	if hostWin.IsOpen() {
		hostWin.Close()
	}
	hostWin.Free()
	fb.Free()
	ctx.Free()
	return paths, count, nil
}
