// The file browser: Blender's File Browser composite, its keymap, properties,
// file operations and the blocking dialog. Port of upstream
// kit/intern/kit_filebrowser.c and kit_fileops.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filemodel

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"

	"github.com/emad-elsaid/bui-go/kit/widgets/text"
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
	fbHistoryMax = 64
	fbRecentMax  = 10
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

// Browser is FBData shared by a browser and its owned file list.
type Browser struct {
	Self      kit.Widget
	Mode      kit.FBMode
	Multiple  bool
	State     FBState
	Dir       string
	ExecLabel string
	Err       string
	Confirm   string // Path armed for delete
	armedName string // filename field text when armed

	// listing (FileList)
	All         []FBEntry
	vis         []int // visible entries: filtered and sorted
	Nvis        int
	Active      int // visible index, -1 none
	Anchor      int
	Sort        FBSort
	Invert      bool
	Search      string
	Filters     []FBFilter
	ScrollerHot bool
	Today       time.Time
	Yesterday   time.Time

	// folder_history.cc
	Back []string
	Fwd  []string

	// fsmenu
	Places        [FBCatNum][]FBPlace
	BookmarksPath string
	bookmarksBad  bool

	Result []string

	// parts; BHidden's value is the show-hidden setting
	BPrev, BNext, BParent, BRefresh, BNewDir *button.Button
	BCancel, BExec                           *button.Button
	Path, Fname                              *text.Text
	SearchF                                  *search.Search
	BHidden                                  *toggle.Toggle
	Side                                     *column.Column

	List     Listing
	FilterDD *dropdown.Dropdown

	// region rects, screen space
	RSide, RHeader, RExec kit.Rect
}

// -- keymap ------------------------------------------------------------

type fbAction func(f *Browser, mods int)

func fbActCancel(f *Browser, mods int) {
	Finish(f, FBStateCancelled)
}

func fbActParent(f *Browser, mods int) {
	GoParent(f)
}

func fbActBack(f *Browser, mods int) {
	GoBack(f)
}

func fbActForward(f *Browser, mods int) {
	GoForward(f)
}

// ActDelete requests deletion of the active entry.
func ActDelete(f *Browser, mods int) {
	Delete(f, f.Active)
}

func fbActRefresh(f *Browser, mods int) {
	Reload(f)
}

func fbActNewFolder(f *Browser, mods int) {
	CreateFolder(f)
}

func fbActRename(f *Browser, mods int) {
	fbRenameBegin(f, f.Active)
}

func fbActActivate(f *Browser, mods int) {
	fbActivate(f)
}

func fbActBookmark(f *Browser, mods int) {
	fbBookmarkDir(f)
}

func fbActHidden(f *Browser, mods int) {
	if f.BHidden != nil {
		f.BHidden.Value = kit.Btof(!ShowHidden(f))
		kit.Invalidate(f.BHidden)
	}
	FilterSort(f)
}

func fbActUp(f *Browser, mods int) {
	to := 0
	if f.Active >= 0 {
		to = f.Active - 1
	}
	Walk(f, to, mods)
}

func fbActDown(f *Browser, mods int) {
	to := 0
	if f.Active >= 0 {
		to = f.Active + 1
	}
	Walk(f, to, mods)
}

func fbActHome(f *Browser, mods int) {
	Walk(f, 0, mods)
}

func fbActEnd(f *Browser, mods int) {
	Walk(f, f.Nvis-1, mods)
}

func fbPageRows(f *Browser) int {
	if f.List == nil {
		return 1
	}
	_, rows, _ := f.List.View(0)

	return max(1, rows-1)
}

func fbActPageUp(f *Browser, mods int) {
	to := max(f.Active, 0)
	Walk(f, to-fbPageRows(f), mods)
}

func fbActPageDown(f *Browser, mods int) {
	to := max(f.Active, 0)
	Walk(f, to+fbPageRows(f), mods)
}

// SelectAll is file.select_all: every file (folders too when choosing
// one), or none.
func SelectAll(f *Browser, on bool) {
	for i := 0; f.Multiple && i < f.Nvis; i++ {
		v := VisEntry(f, i)
		v.Sel = on && v.Kind != FBKindParent &&
			(f.Mode == kit.FBModeDirectory || v.Kind == FBKindFile)
	}
	UpdateExec(f)
	kit.Invalidate(f.List)
}

func fbActSelectAll(f *Browser, mods int) {
	SelectAll(f, true)
}

func fbActDeselectAll(f *Browser, mods int) {
	SelectAll(f, false)
}

// KeymapTable matches Ctrl and Alt exactly; Shift passes through.
var KeymapTable = []struct {
	Keysym string
	Mods   int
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
	{"Delete", 0, ActDelete},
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

// Keymap is fb_keymap: 1 when handled.
func Keymap(f *Browser, e *kit.InputEvent) int {
	mods := e.Mods & (kit.Ctrl | kit.Alt)
	if f.Confirm != "" && (!kit.KeysymIs(e.Keysym, "Delete") || fbFieldText(f) != f.armedName) {
		fbConfirmCancel(f)
		if kit.KeysymIs(e.Keysym, "Escape") {
			return 1
		}
	}

	for _, k := range KeymapTable {
		if mods == k.Mods && kit.KeysymIs(e.Keysym, k.Keysym) {
			k.fn(f, e.Mods)

			return 1
		}
	}

	return 0
}

// -- properties --------------------------------------------------------

// ApplyFile is the "file" property: a name, or a path whose folder becomes
// the directory (Tk's initialfile).
func ApplyFile(f *Browser, v string) {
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
		Navigate(f, dir, false)
	}
	if f.Fname != nil {
		f.Fname.Text = name
		kit.Invalidate(f.Fname)
	}
	UpdateExec(f)
}

// -- navigation and history --------------------------------------------

func fbHistoryPush(stack []string, dir string) []string {
	if len(stack) == fbHistoryMax {
		stack = stack[1:]
	}

	return append(stack, dir)
}

// HistoryFree clears both directory history stacks.
func (f *Browser) HistoryFree() {
	f.Back = nil
	f.Fwd = nil
}

// fbHistoryStep is file.previous / file.next: pop one stack, push the
// current folder on the other.
func fbHistoryStep(f *Browser, from, to *[]string) {
	if len(*from) == 0 {
		return
	}
	*to = fbHistoryPush(*to, f.Dir)
	d := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	Navigate(f, d, false)
}

// GoBack visits the preceding directory in the history.
func GoBack(f *Browser) {
	fbHistoryStep(f, &f.Back, &f.Fwd)
}

// GoForward revisits the next directory after going back.
func GoForward(f *Browser) {
	fbHistoryStep(f, &f.Fwd, &f.Back)
}

func fbUpdateParts(f *Browser) {
	if f.Path != nil {
		f.Path.Text = f.Dir
		kit.Invalidate(f.Path)
	}
	f.BPrev.SetEnabled(len(f.Back) > 0)
	f.BNext.SetEnabled(len(f.Fwd) > 0)
	f.BParent.SetEnabled(!fbOSPathIsRoot(f.Dir))
	kit.Invalidate(f.Side)
	UpdateExec(f)
}

// Navigate is ED_file_change_dir / folder_history.
func Navigate(f *Browser, dirIn string, history bool) {
	dir := dirIn
	if dir == "" {
		dir = "."
	}
	dir = PathNormalize(dir)
	f.Confirm = ""
	dir = PathSlashEnsure(dir)
	if !PathIsDir(dir) { // keep the current folder
		if f.Path != nil {
			f.Path.Text = f.Dir
			kit.Invalidate(f.Path)
		}

		return
	}
	if history && f.Dir != "" && dir != f.Dir {
		f.Back = fbHistoryPush(f.Back, f.Dir)
		f.Fwd = nil
	}
	f.Dir = dir
	ReadDir(f)
	f.Active = -1
	f.Anchor = -1
	FilterSort(f)
	if f.List != nil {
		f.List.ResetView()
	}
	fbUpdateParts(f)
	kit.Emit(f.Self, kit.EvChange, nil, 0, 0)
}

// GoParent visits the parent directory when one exists.
func GoParent(f *Browser) {
	if p, ok := PathParent(f.Dir); ok {
		Navigate(f, p, true)
	}
}

// Reload rescans the current directory.
func Reload(f *Browser) {
	active, anchor := fbRowName(f, f.Active), fbRowName(f, f.Anchor)
	ReadDir(f)
	fbFilterSortKeep(f, active, anchor)
}

// -- new folder, rename, delete ----------------------------------------

func fbSelectByName(f *Browser, name string) {
	for k := range f.Nvis {
		if VisEntry(f, k).Name == name {
			ClickSelect(f, k, 0)
			f.reveal(k)

			return
		}
	}
}

// CreateFolder is file.directory_new: "untitled", "untitled.001", ...
func CreateFolder(f *Browser) {
	name := "untitled"

	p := PathJoin(f.Dir, name)
	for i := 1; PathExists(p) && i < 1000; i++ {
		name = fmt.Sprintf("untitled.%03d", i)
		p = PathJoin(f.Dir, name)
	}
	if !fbOSMkdir(p) {
		f.Err = "Could not create new folder"
		kit.Invalidate(f.List)

		return
	}
	Reload(f)
	fbSelectByName(f, name)
	fbRenameBegin(f, f.Active)
}

// Rename is renamebutton_cb: refuse separators and names that exist.
func Rename(f *Browser, i int, nameIn string) bool {
	e := VisEntry(f, i)
	name := RenameName(nameIn)
	if e == nil || name == e.Name {
		return false
	}
	from := PathJoin(f.Dir, e.Name)
	to := PathJoin(f.Dir, name)
	invalid := name == "" || name == "." || name == ".." || strings.IndexByte(name, fbOSSep()) >= 0
	if invalid || RenameTo(from, to) != nil {
		f.Err = fmt.Sprintf("Could not rename \"%s\"", e.Name)
		kit.Invalidate(f.List)

		return false
	}
	Reload(f)
	fbSelectByName(f, name)

	return true
}

// RenameTo renames without replacing; only a case-only rename of one entry may target an existing name.
func RenameTo(from, to string) error {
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

// Delete is a Go addition: the first call arms a confirmation, a second
// call on the same entry removes it (the link itself for symlinks).
func Delete(f *Browser, i int) bool {
	e := VisEntry(f, i)
	if e == nil || e.Kind == FBKindParent {
		return false
	}
	p := PathJoin(f.Dir, e.Name)
	if f.Confirm != p {
		f.Confirm = p
		f.armedName = fbFieldText(f)
		f.Err = ""
		kit.Invalidate(f.List)

		return false
	}
	f.Confirm = ""
	if err := os.Remove(p); err != nil {
		f.Err = fmt.Sprintf("Could not delete \"%s\": %s", e.Name, fbErrReason(err))
		kit.Invalidate(f.List)

		return false
	}
	Reload(f)

	return true
}

func fbFieldText(f *Browser) string {
	if f.Fname == nil {
		return ""
	}

	return f.Fname.Text
}

// fbConfirmCancel drops an armed delete.
func fbConfirmCancel(f *Browser) {
	if f.Confirm != "" {
		f.Confirm = ""
		kit.Invalidate(f.List)
	}
}

// ConfirmText is the status line of an armed delete.
func ConfirmText(f *Browser) string {
	if f.Confirm == "" {
		return ""
	}

	return fmt.Sprintf("Press Delete again to permanently delete \"%s\" (Esc cancels)", PathBasename(f.Confirm))
}

// -- execute and cancel ------------------------------------------------

// UpdateExec is file_draw_check_exists: "Overwrite" when saving over a file.
func UpdateExec(f *Browser) {
	labels := [...]string{"Open", "Save", "Accept"}
	typed := ""
	if f.Fname != nil {
		typed = f.Fname.Text
	}
	p := PathResolve(f.Dir, typed)
	overwrite := f.Mode == kit.FBModeSave && typed != "" && PathExists(p) && !PathIsDir(p)
	label := labels[f.Mode]
	if overwrite {
		label = "Overwrite"
	} else if f.ExecLabel != "" {
		label = f.ExecLabel
	}
	if f.BExec != nil && f.BExec.Text != label {
		f.BExec.Text = label
		kit.Relayout(f.BExec)
	}
	kit.Invalidate(f.BExec)
}

// Finish is fb_finish.
func Finish(f *Browser, state FBState) {
	f.State = state
	if state == FBStateChosen {
		AddRecent(f, f.Dir)
		SaveBookmarks(f)
	}
	kit.Emit(f.Self, kit.EvSubmit, nil, float64(state), 0)
}

func fbChoose(f *Browser, paths []string) {
	f.Result = append([]string(nil), paths...)
	Finish(f, FBStateChosen)
}

// fbSubmitDirectory: a single selected folder is the answer, else the
// current one.
func fbSubmitDirectory(f *Browser) {
	p := f.Dir
	if count, last := CountSelected(f, false); count == 1 {
		p = PathJoin(f.Dir, VisEntry(f, last).Name)
	}
	fbChoose(f, []string{PathStripSlash(p)})
}

// fbSubmitSelection is several selected files ("multiple").
func fbSubmitSelection(f *Browser) bool {
	n, _ := CountSelected(f, true)
	if f.Mode != kit.FBModeOpen || !f.Multiple || n < 2 {
		return false
	}
	v := make([]string, 0, n)

	for i := range f.Nvis {
		e := VisEntry(f, i)
		if e.Sel && e.Kind == FBKindFile {
			v = append(v, PathJoin(f.Dir, e.Name))
		}
	}
	fbChoose(f, v)

	return true
}

// Submit is file_exec / FILE_OT_execute.
func Submit(f *Browser) {
	f.Result = nil
	if f.Mode == kit.FBModeDirectory {
		fbSubmitDirectory(f)

		return
	}
	typed := ""
	if f.Fname != nil {
		typed = f.Fname.Text
	}
	p := PathResolve(f.Dir, typed)
	if typed != "" && PathIsDir(p) { // a typed folder: go there
		f.Fname.Text = ""
		Navigate(f, p, true)

		return
	}
	if fbSubmitSelection(f) {
		return
	}
	if typed == "" { // no name: a selected folder opens
		a := VisEntry(f, f.Active)
		if a != nil && a.Sel && a.Kind != FBKindFile {
			OpenEntry(f, f.Active)
		}

		return
	}
	if f.Mode == kit.FBModeOpen && !PathExists(p) {
		f.Err = fmt.Sprintf("File not found: %s", typed)
		kit.Invalidate(f.List)

		return
	}
	fbChoose(f, []string{p})
}

// OpenEntry enters a folder or submits a file on double click.
func OpenEntry(f *Browser, i int) {
	e := VisEntry(f, i)
	if e == nil || e.Kind == FBKindFile {
		Submit(f)

		return
	}
	p := f.Dir
	if e.Kind == FBKindParent {
		if parent, ok := PathParent(p); ok {
			p = parent
		}
	} else {
		p = PathJoin(f.Dir, e.Name)
	}
	Navigate(f, p, true)
}

// fbActivate is Return: a selected folder opens, else execute.
func fbActivate(f *Browser) {
	a := VisEntry(f, f.Active)
	if a != nil && a.Sel && a.Kind != FBKindFile && f.Mode != kit.FBModeDirectory {
		OpenEntry(f, f.Active)
	} else {
		Submit(f)
	}
}
