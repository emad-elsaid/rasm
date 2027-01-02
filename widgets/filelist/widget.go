// SPDX-License-Identifier: GPL-3.0-or-later

// Package filelist displays a sortable directory listing with inline renaming.
package filelist

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/rename"
	"github.com/emad-elsaid/rasm/internal/scalar"
	editing "github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

// Filelist displays the filtered entries of its owning browser.
type Filelist struct {
	rasm.Base

	caption   text.Text
	Hot       int
	Edit      *editing.Editor
	Scroll    int
	browser   *Browser
	DragMode  int
	dragOrig  int
	RenameRow int
}

type fbColumn struct {
	name  string
	sort  FBSort
	align int
}

type fbLayout struct {
	borderX, borderY, padTop, tileW, tileH, headerH, itemH, prvW, colPad int
	colW                                                                 [fbColNum]int
}

// FBKind distinguishes files, directories and the parent entry.
type FBKind int

// FBSort selects the name, modification time or size column for sorting.
type FBSort int

// FBCategory identifies a places panel in display order.
type FBCategory int

// FBEntry describes one file, directory or parent row.
type FBEntry struct {
	Name   string
	Kind   FBKind
	Hidden bool
	Link   bool
	Sel    bool
	Size   int64
	Mtime  time.Time

	// cached on first draw
	hasDetails bool
	icon       icons.Icon
	date       string
	sizeStr    string
}

// FBPlace describes a directory shortcut in the places menu.
type FBPlace struct {
	Path  string
	Label string
	Icon  icons.Icon
}

// FBFilter is one dropdown entry.
type FBFilter struct {
	Label string
	Pats  []string
}

// Browser holds the directory and selection state shared by a browser and its file list.
type Browser struct {
	List            *Filelist
	directoriesOnly bool
	hidden          bool
	filter          int
	OnNavigate      func(valid bool)
	OnSelect        func(name string)
	OnSubmit        func()
	OnCancel        func()
	OnHidden        func(bool)
	FieldText       func() string
	HistoryLimit    int

	Multiple bool

	dir string

	Err       string
	confirm   string // Path armed for delete
	armedName string // filename field text when armed

	// Directory listing
	all []FBEntry
	vis []int // visible entries: filtered and sorted

	active      int // visible index, -1 none
	anchor      int
	sort        FBSort
	invert      bool
	search      string
	filters     []FBFilter
	scrollerHot bool
	today       time.Time
	yesterday   time.Time

	back []string
	fwd  []string

	places FBPlaces
}

// FBPlaces stores directory shortcuts independently of a list or dialog.
type FBPlaces struct {
	items         [FBCatNum][]FBPlace
	views         [FBCatNum]map[*rasm.Base]struct{}
	BookmarksPath string
	RecentLimit   int
	bookmarksBad  bool
}

// -- keymap ------------------------------------------------------------

type fbAction func(f *Browser, mods int)

// Shortcut identifies a key binding in the file browser.
type Shortcut struct {
	Keysym string
	Mods   int
	fn     fbAction
}

// fbUserDir is one of the six user folders, by its name in $HOME.
type fbUserDir struct {
	xdgKey, name string
	icon         icons.Icon
}

const fbWheelRows = 2

const (
	fbColName = 0
	fbColDate = 1
	fbColSize = 2
	fbColNum  = 3
)

const (
	// FBKindFile marks a file subject to filename filters.
	FBKindFile FBKind = iota
	// FBKindDir marks a directory the user can enter.
	FBKindDir
	// FBKindParent navigates up one directory and bypasses filtering.
	FBKindParent
)

const (
	// FBSortAlpha orders entries by name.
	FBSortAlpha FBSort = iota
	// FBSortTime orders entries by modification time.
	FBSortTime
	// FBSortSize orders entries by byte count.
	FBSortSize
)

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

// Init binds the filelist at its final address.
func (w *Filelist) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.caption.Meta.SetDecorative()

	w.Hot, w.RenameRow = -1, -1
	w.browser = &Browser{List: w, active: -1, anchor: -1}
}

// ChildCount reports the number of inline controls.
func (*Filelist) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *Filelist) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.caption
	}

	return nil
}

// HoveredIndex returns the hovered file row or -1.
func (w *Filelist) HoveredIndex() int {
	return w.Hot
}

// Browser returns the directory state backing the list.
func (w *Filelist) Browser() *Browser {
	return w.browser
}

// ResetView clears the scroll offset and hover row after navigation.
func (w *Filelist) ResetView() {
	w.Scroll = 0
	w.Hot = -1
}

// SetScroll changes the vertical scroll offset in pixels.
func (w *Filelist) SetScroll(px int) {
	w.Scroll = px
	w.Relayout()
	w.Invalidate()
}

// ActiveEdit returns the current rename editor.
func (w *Filelist) ActiveEdit() *editing.Editor {
	return w.Edit
}

// ClearEdit drops the rename buffer on completion or detachment.
func (w *Filelist) ClearEdit() {
	w.Edit = nil
}

// Ime exposes composition during a rename.
func (w *Filelist) Ime() *editing.Composition {
	if w.Edit == nil {
		return nil
	}

	return &w.Edit.Ime
}

// PlaceIME updates rename geometry when its row is visible.
func (w *Filelist) PlaceIME(rd *rasm.Renderer) {
	if w.Edit == nil {
		return
	}

	w.Edit.Ime.CandValid, w.Edit.Ime.CaretValid = false, false
	w.Edit.Ime.SetAnchor(image.Rectangle{})

	if w.RenameRow < 0 || w.RenameRow >= len(w.browser.vis) {
		return
	}

	l := fbListLayout(rd, w)
	tile := fbTileRect(w, &l, w.RenameRow)

	if !tile.Overlaps(fbViewRect(w, &l)) {
		return
	}

	rect := fbNameRect(tile, &l, int(0.1*float32(rd.Unit())))
	textfield.PlaceEdit(w.Edit, rd, &rect)
}

// DeleteSelection removes the selected part of the filename before composition.
func (w *Filelist) DeleteSelection() bool {
	return w.Edit != nil && w.Edit.DeleteSelection()
}

// DeleteSurrounding removes text around the caret during a rename.
func (w *Filelist) DeleteSurrounding(before, after int) bool {
	return textfield.DeleteSurrounding(&w.Base, w.Edit, before, after)
}

// BeginRename opens the inline editor for row i and scrolls it into view.
func (w *Filelist) BeginRename(i int, name string) {
	w.RenameRow = i

	edit := textfield.BeginEdit(w, name, true)

	if edit == nil {
		if w.Edit == nil {
			w.RenameRow = -1
		}

		return
	}

	if w.RenameRow < 0 {
		w.cancelRename()

		return
	}

	w.Edit = edit
	w.Reveal(w.RenameRow)
}

// ActDelete requests deletion of the active entry.
func ActDelete(f *Browser, mods int) {
	f.Delete(f.active)
}

// KeymapTable matches Ctrl and Alt exactly; Shift passes through.
func KeymapTable() []Shortcut {
	return []Shortcut{
		{"Escape", 0, fbActCancel},
		{"BackSpace", 0, fbActParent},
		{"Up", input.Alt, fbActParent},
		{"Left", input.Alt, fbActBack},
		{"Right", input.Alt, fbActForward},
		{"h", input.Ctrl, fbActHidden},
		{"b", input.Ctrl, fbActBookmark},
		{"r", 0, fbActRefresh},
		{"i", 0, fbActNewFolder},
		{"Delete", 0, ActDelete},
		{"F2", 0, fbActRename},
		{"Return", input.Ctrl, fbActRename},
		{"Return", 0, fbActActivate},
		{"KP_Enter", 0, fbActActivate},
		{"Up", 0, fbActUp},
		{"Down", 0, fbActDown},
		{"Home", 0, fbActHome},
		{"End", 0, fbActEnd},
		{"Prior", 0, fbActPageUp},
		{"Next", 0, fbActPageDown},
		{"a", 0, fbActSelectAll},
		{"a", input.Alt, fbActDeselectAll},
	}
}

// RenameTo renames without replacing; only a case-only rename of one entry may target an existing name.
func RenameTo(from, to string) error {
	if fbCaseOnlyRename(from, to) {
		return os.Rename(from, to)
	}

	return rename.NoReplace(from, to)
}

// FileIcon chooses an icon from the filename extension.
func FileIcon(name string) icons.Icon {
	dot := strings.LastIndexByte(name, '.')
	if dot < 0 {
		return icons.FileBlank()
	}

	suffix := name[dot:]
	if len(suffix) >= 7 && suffix[:6] == ".blend" && suffix[6] >= '0' && suffix[6] <= '9' {
		return icons.FileBackup() // Numbered backups start with .blend1.
	}

	var folded [len(".fountain")]byte

	if len(suffix) > len(folded) {
		return icons.FileBlank()
	}

	for i := range len(suffix) {
		folded[i] = fbFold(suffix[i])
	}

	switch string(folded[:len(suffix)]) {
	case ".blend":
		return icons.FileBlend()
	case ".py":
		return icons.FileScript()
	case ".txt", ".glsl", ".osl", ".data", ".pov", ".ini", ".mcr", ".inc", ".fountain",
		".toml", ".md", ".json", ".c", ".h", ".cc", ".hh", ".cpp", ".rs",
		".js", ".ts", ".css", ".html", ".xml", ".yaml", ".yml", ".csv", ".log",
		".cfg":
		return icons.FileText()
	case ".ttf", ".pfb", ".otf", ".woff", ".woff2":
		return icons.FileFont()
	case ".vdb":
		return icons.FileVolume()
	case ".zip", ".tar", ".gz", ".xz", ".bz2", ".7z", ".zst":
		return icons.FileArchive()
	case ".abc", ".usd", ".usda", ".usdc", ".usdz", ".obj", ".mtl", ".3ds", ".fbx",
		".glb", ".gltf", ".svg", ".pdf", ".ply", ".stl":
		return icons.File3d()
	case ".png", ".tga", ".bmp", ".jpg", ".jpeg", ".sgi", ".rgb", ".rgba", ".tif",
		".tiff", ".tx", ".jp2", ".j2c", ".hdr", ".dds", ".dpx", ".cin", ".exr",
		".psd", ".pdd", ".psb", ".webp", ".avif", ".gif":
		return icons.FileImage()
	case ".avi", ".flc", ".mov", ".movie", ".mp4", ".m4v", ".m2v", ".m2t", ".m2ts",
		".mts", ".mv", ".avs", ".wmv", ".ogv", ".ogg", ".r3d", ".dv", ".mpeg",
		".mpg", ".mpg2", ".vob", ".mkv", ".flv", ".divx", ".xvid", ".mxf", ".webm":
		return icons.FileMovie()
	case ".wav", ".mp2", ".mp3", ".ac3", ".aac", ".flac", ".wma", ".eac3", ".aif",
		".aiff", ".m4a", ".mka", ".opus":
		return icons.FileSound()
	}

	return icons.FileBlank()
}

// GlobMatch matches case-insensitive patterns with *, ?, character classes and backslash escapes.
func GlobMatch(p, s string) bool {
	plain := !strings.ContainsAny(p, "[\\")
	star, retry := -1, 0

	pi, si := 0, 0
	for si < len(s) {
		cp, cs := byte(0), fbFold(s[si])
		if pi < len(p) {
			cp = fbFold(p[pi])
		}

		k, special := 0, false
		if !plain && pi < len(p) && (p[pi] == '[' || p[pi] == '\\') {
			k = fbSpecialMatch(p[pi:], cs)
			special = k&1 != 0
		}

		switch {
		case pi < len(p) && p[pi] == '*':
			star = pi
			pi++

			retry = si
		case pi < len(p) && (p[pi] == '?' || cp == cs) && (plain || (p[pi] != '[' && p[pi] != '\\')):
			pi++

			si++
		case special:
			pi += k >> 1
			si++
		case star >= 0:
			pi = star + 1
			retry++

			si = retry
		default:
			return false
		}
	}

	for pi < len(p) && p[pi] == '*' {
		pi++
	}

	return pi == len(p)
}

// SearchPattern surrounds the search text with wildcards.
func SearchPattern(search string) string {
	return "*" + search + "*"
}

// ParseFilter splits "Label\tpattern pattern ..." and prefixes dot extensions with a wildcard.
func ParseFilter(s string) FBFilter {
	label, rest := s, s
	if before, after, ok := strings.Cut(s, "\t"); ok {
		label = before
		rest = after
	}

	flt := FBFilter{Label: label}

	for rest != "" {
		rest = strings.TrimLeft(rest, " ;,")

		n := strings.IndexAny(rest, " ;,")

		if n < 0 {
			n = len(rest)
		}

		if n > 0 {
			pat := rest[:n]
			if pat[0] == '.' {
				pat = "*" + pat
			}

			flt.Pats = append(flt.Pats, pat)
		}

		rest = rest[n:]
	}

	return flt
}

// OSBookmarksPath locates bookmarks.txt under the user's configuration directory.
func OSBookmarksPath() string {
	if xch := os.Getenv("XDG_CONFIG_HOME"); xch != "" {
		return PathJoin(PathJoin(xch, "rasm"), "bookmarks.txt")
	}

	if home := os.Getenv("HOME"); home != "" {
		return home + "/.config/rasm/bookmarks.txt"
	}

	return ""
}

// PathSlashEnsure adds a trailing path separator if needed.
func PathSlashEnsure(p string) string {
	if p == "" || !fbOSIsSep(p[len(p)-1]) {
		return p + string(fbOSSep())
	}

	return p
}

// PathStripSlash removes trailing separators while preserving roots.
func PathStripSlash(p string) string {
	for len(p) > 1 && fbOSIsSep(p[len(p)-1]) && !fbOSPathIsRoot(p) {
		p = p[:len(p)-1]
	}

	return p
}

// PathParent returns the parent directory and reports whether one exists.
func PathParent(p string) (string, bool) {
	if fbOSPathIsRoot(p) {
		return p, false
	}

	i := len(p)
	for i > 0 && fbOSIsSep(p[i-1]) {
		i--
	}

	for i > 0 && !fbOSIsSep(p[i-1]) {
		i--
	}

	if i == 0 {
		return p, false
	}

	return p[:i], true
}

// PathJoin joins a directory and filename with a path separator.
func PathJoin(dir, file string) string {
	if len(dir) > 0 && !fbOSIsSep(dir[len(dir)-1]) {
		return dir + string(fbOSSep()) + file
	}

	return dir + file
}

// PathIsDir reports whether the path names a directory.
func PathIsDir(p string) bool {
	st, err := os.Stat(p)

	return err == nil && st.IsDir()
}

// PathExists reports whether the path resolves to an existing entry.
func PathExists(p string) bool {
	_, err := os.Stat(p)

	return err == nil
}

// PathBasename returns the last component, ignoring trailing separators.
func PathBasename(p string) string {
	n := len(p)
	for n > 1 && fbOSIsSep(p[n-1]) {
		n--
	}

	s := n
	for s > 0 && !fbOSIsSep(p[s-1]) {
		s--
	}

	return p[s:n]
}

// PathCollapse simplifies separators, dot and parent components while preserving the root.
func PathCollapse(p string) string {
	root := fbOSRootLen(p)
	out := p[:root]

	i := root
	for i < len(p) {
		for i < len(p) && fbOSIsSep(p[i]) {
			i++
		}

		j := i
		for j < len(p) && !fbOSIsSep(p[j]) {
			j++
		}

		n := j - i
		if n == 2 && p[i] == '.' && p[i+1] == '.' {
			for len(out) > root && !fbOSIsSep(out[len(out)-1]) {
				out = out[:len(out)-1]
			}

			if len(out) > root+1 {
				out = out[:len(out)-1]
			} else {
				out = out[:root]
			}
		} else if n > 0 && (n != 1 || p[i] != '.') {
			out += string(fbOSSep()) + p[i:j]
		}

		i = j
	}

	if len(out) == root {
		out += string(fbOSSep())
	}

	return out
}

// PathNormalize returns a simplified absolute path.
func PathNormalize(p string) string {
	return PathCollapse(fbPathAbsolute(p))
}

// PathResolve resolves a typed name or path relative to dir.
func PathResolve(dir, typed string) string {
	out := typed
	if !fbOSPathIsAbsolute(typed) && (len(typed) == 0 || typed[0] != '~') {
		out = PathJoin(dir, typed)
	}

	return PathNormalize(out)
}

// XdgUserDirs reads user-dirs.dirs and expands $HOME/ in directory values.
func XdgUserDirs(home string) map[string]string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		dir = home + "/.config"
	}

	fp, err := os.DirFS(dir).Open("user-dirs.dirs")
	if err != nil {
		return nil
	}

	defer func() { _ = fp.Close() }()

	dirs := map[string]string{}

	sc := bufio.NewScanner(fp)
	for sc.Scan() {
		key, v, ok := strings.Cut(sc.Text(), "=")
		if !ok || len(v) < 2 || v[0] != '"' || v[len(v)-1] != '"' {
			continue
		}

		v = v[1 : len(v)-1]
		if strings.HasPrefix(v, "$HOME/") {
			v = home + "/" + v[6:]
		}

		if _, dup := dirs[key]; !dup {
			dirs[key] = v
		}
	}

	return dirs
}

// MountUnescape decodes the octal escapes /proc/mounts uses.
func MountUnescape(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}

	var b strings.Builder

	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) && mountOctal(s[i+1:i+4]) {
			b.WriteByte((s[i+1]-'0')<<6 | (s[i+2]-'0')<<3 | (s[i+3] - '0'))

			i += 3

			continue
		}

		b.WriteByte(s[i])
	}

	return b.String()
}

// DefaultBookmarksPath uses $RASM_BOOKMARKS or the user's configuration directory.
func DefaultBookmarksPath() string {
	if env := os.Getenv("RASM_BOOKMARKS"); env != "" {
		return env
	}

	return OSBookmarksPath()
}

// StrcasecmpNatural compares digit runs numerically and sorts periods before spaces.
func StrcasecmpNatural(s1, s2 string) int {
	lower1, lower2 := strings.ToLower(s1), strings.ToLower(s2)
	tiebreaker := 0

	for lower1 != "" && lower2 != "" {
		c1, c2 := lower1[0], lower2[0]
		if isASCIIDigit(c1) && isASCIIDigit(c2) {
			a, width1 := digitRun(lower1)
			b, width2 := digitRun(lower2)

			if c := cmp.Compare(len(a), len(b)); c != 0 {
				return c
			}

			if c := strings.Compare(a, b); c != 0 {
				return c
			}

			// Equal numbers differ in width only by leading zeros.
			tiebreaker = cmp.Or(tiebreaker, cmp.Compare(width1, width2))
			lower1, lower2 = lower1[width1:], lower2[width2:]

			continue
		}

		switch {
		case c1 == c2:
			lower1, lower2 = lower1[1:], lower2[1:]
		case c1 == '.': // "foo.bar" comes before "foo 1.bar"
			return -1
		case c2 == '.':
			return 1
		default:
			return cmp.Compare(c1, c2)
		}
	}

	if tiebreaker != 0 {
		return tiebreaker
	}

	// still unequal only by case
	return strings.Compare(s1, s2)
}

// StrFormatByteUnit formats bytes in binary or decimal units, keeping at least one decimal place from MiB or MB upward.
func StrFormatByteUnit(bytes int64, base10 bool) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"}
	base := 1024.0

	if base10 {
		units = []string{"B", "KB", "MB", "GB", "TB", "PB"}
		base = 1000
	}

	converted := float64(bytes)

	order := 0
	for math.Abs(converted) >= base && order+1 < len(units) {
		converted /= base
		order++
	}

	decimals := max(order-1, 0)
	s := strconv.FormatFloat(converted, 'f', decimals, 64)

	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		s = strings.TrimRight(s, "0")
		if len(s) == dot+1 {
			s += "0"
		}
	}

	return s + " " + units[order]
}

func columnInfo(c int) fbColumn {
	switch c {
	case fbColDate:
		return fbColumn{"Date Modified", FBSortTime, rasm.AlignLeft}
	case fbColSize:
		return fbColumn{"Size", FBSortSize, rasm.AlignRight}
	}

	return fbColumn{"Name", FBSortAlpha, rasm.AlignLeft}
}

func fbListLayout(rd *rasm.Renderer, n *Filelist) fbLayout {
	var l fbLayout

	u := rd.Unit()

	l.borderX = int(0.4 * float32(u))
	l.borderY = int(0.05 * float32(u))
	l.padTop = 2 * l.borderY

	l.tileH = scalar.IRound(scalar.Ceil(rd.FontSize()*1.25) * 1.4) // 1.4 times the font height
	l.tileW = max(0, n.W-2*l.borderX)
	l.headerH = int(float32(l.tileH)*1.2) + 2*l.borderY
	l.itemH = l.tileH + 2*l.borderY

	l.prvW = int(float32(u) * 0.8)
	l.colPad = int(0.5 * float32(u))
	l.colW[fbColDate] = int(text.PlainWidth(rd, "30 Sep 2099 03:59") + 2*float32(l.colPad) + 0.5*float32(u))
	l.colW[fbColSize] = int(text.PlainWidth(rd, "098.7 MiB") + 2*float32(l.colPad))

	if available := max(0, l.tileW-4*u); l.colW[fbColDate]+l.colW[fbColSize] > available {
		l.colPad = int(0.2 * float32(u))
		available = min(available, int(text.PlainWidth(rd, "30 Sep 2099")+text.PlainWidth(rd, "098.7 MiB"))+4*l.colPad)
		l.colW[fbColDate] = available * 55 / 100
		l.colW[fbColSize] = available - l.colW[fbColDate]
	}

	l.colW[fbColName] = l.tileW - l.colW[fbColDate] - l.colW[fbColSize]

	return l
}

func fbColumnX(n *Filelist, l *fbLayout, c int) int {
	x := n.X
	for k := range c {
		x += l.colW[k]
	}

	return x
}

func fbColumnAt(n *Filelist, l *fbLayout, x int) int {
	for c := range fbColNum {
		if x >= fbColumnX(n, l, c) && x < fbColumnX(n, l, c+1) {
			return c
		}
	}

	return -1
}

func fbContentH(n *Filelist, l *fbLayout) int {
	return len(n.browser.vis)*l.itemH + 2*l.padTop
}

func fbViewH(n *Filelist, l *fbLayout) int {
	return max(0, n.H-l.headerH)
}

func fbMaxScroll(n *Filelist, l *fbLayout) int {
	return max(0, fbContentH(n, l)-fbViewH(n, l))
}

func fbViewRect(n *Filelist, l *fbLayout) image.Rectangle {
	return rasm.Pixels(n.X, n.Y+l.headerH, n.W, fbViewH(n, l))
}

// fbTileRect returns the tile bounds in screen coordinates, with y increasing downward.
func fbTileRect(n *Filelist, l *fbLayout, i int) image.Rectangle {
	y := n.Y + l.headerH + l.padTop + l.borderY + i*l.itemH - n.Scroll

	return rasm.Pixels(n.X+l.borderX, y, l.tileW, l.tileH)
}

func fbNameRect(tile image.Rectangle, l *fbLayout, pad int) image.Rectangle {
	tile.Max.X = tile.Min.X + l.colW[fbColName] - l.borderX

	tile.Min.X += l.prvW + 2*pad + 1

	return tile
}

// RowRect returns the tile bounds for visible entry i in window coordinates.
func (w *Filelist) RowRect(i int) image.Rectangle {
	l := fbListLayout(rasm.RendererOf(w), w)

	return fbTileRect(w, &l, i)
}

func fbRowAt(n *Filelist, l *fbLayout, y int) int {
	rel := y - (n.Y + l.headerH + l.padTop) + n.Scroll
	i := -1

	if y >= n.Y+l.headerH && rel >= 0 {
		i = rel / l.itemH
	}

	if i < len(n.browser.vis) {
		return i
	}

	return -1
}

func fbHasScroller(n *Filelist, l *fbLayout) bool {
	return fbContentH(n, l) > fbViewH(n, l)
}

func fbScrollerRects(n *Filelist, l *fbLayout) (track, thumb image.Rectangle) {
	wide := n.browser.scrollerHot || n.DragMode == 1
	area := fbViewRect(n, l)
	alpha := 0

	if wide {
		alpha = 255
	}

	return n.Ctx().ScrollerRects(area, n.Scroll, fbContentH(n, l), alpha)
}

// -- drawing -----------------------------------------------------------

// fbDrawName clips long names in the middle.
func fbDrawName(rd *rasm.Renderer, n *Filelist, rect image.Rectangle, s string, col color.NRGBA) {
	if text.PlainWidth(rd, s) > float32(rect.Dx()) {
		if line := rd.TextLayout(s, false); line != nil {
			s = line.MiddleEllipsis(float32(rect.Dx()) - text.PlainWidth(rd, "…"))
		}
	}

	n.caption.Paint(rd, rect, s, col, rasm.AlignLeft, 0)
}

func fbDrawTileBackground(rd *rasm.Renderer, r image.Rectangle, i int, selected, highlighted bool) color.NRGBA {
	w := rd.Theme.ListItem
	state := 0

	if selected {
		w.Inner, w.Outline, w.Text = w.InnerSel, w.OutlineSel, w.TextSel

		state |= rasm.STSelect
	}

	if highlighted { // hover: at least 10%
		state |= rasm.STHover

		w.Inner.A = min(229, w.Inner.A) + 26
	}

	w = rd.ItemState(i, w, state)

	bgF, outlineF := colors.RGBA(w.Inner), colors.RGBA(w.Outline)
	rad := w.Roundness * float32(rd.Unit())

	if outlineF[3] > 0 {
		rd.RoundBox(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rad, rasm.CnrAll, outlineF)
	}

	if bgF[3] > 0 {
		in := 0
		if outlineF[3] > 0 {
			in = 1
		}

		rd.RoundBox(float32(r.Min.X+in), float32(r.Min.Y+in), float32(r.Dx()-2*in), float32(r.Dy()-2*in),
			max(0, rad-float32(in)), rasm.CnrAll, bgF)
	}

	return w.Text
}

// fbDrawBackground shades alternating rows.
func fbDrawBackground(rd *rasm.Renderer, n *Filelist, l *fbLayout, first, rows int) {
	alt := colors.Over(rd.Theme.FileRowAlternate, rd.Theme.FileBack)
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.FileBack)

	for i := first | 1; i < first+rows; i += 2 {
		rd.Fill(float32(n.X), float32(fbTileRect(n, l, i).Min.Y-l.borderY), float32(n.W),
			float32(l.itemH), alt)
	}
}

func fbDrawRow(rd *rasm.Renderer, n *Filelist, l *fbLayout, i int) {
	f := n.browser
	e := f.entryAt(i)
	t := fbTileRect(n, l, i)

	icon, date, size := f.EntryDetails(i)

	renaming := n.Edit != nil && i == n.RenameRow
	padx := int(0.1 * float32(rd.Unit()))

	var col color.NRGBA

	if !renaming {
		col = fbDrawTileBackground(rd, t, i, e.Sel, n.Hovered() && i == n.Hot)
	}

	alpha := float32(1)
	if e.Hidden {
		alpha = 0.5 // Hidden files use half opacity.
	}

	rd.Icon(icon, float32(t.Min.X+padx)+float32(l.prvW)*0.5,
		float32(t.Min.Y)+float32(t.Dy())*0.5, nil, alpha, 0)

	tr := fbNameRect(t, l, padx)

	if renaming {
		const state = rasm.STSelect | rasm.STTextInput

		field := rasm.WidgetState(&rd.Theme.Textfield, state)
		textfield.DrawBackground(rd, &field, tr, state, rasm.CnrAll)
		textfield.DrawEdit(n.Edit, rd, &tr, field.Text)
	} else {
		fbDrawName(rd, n, tr, e.Name, col)
	}

	var (
		details [fbColNum]string
		shown   [fbColNum]bool
	)

	if e.Kind != FBKindParent {
		details[fbColDate], shown[fbColDate] = date, true
	}

	if e.Kind == FBKindFile {
		details[fbColSize], shown[fbColSize] = size, true
	}

	for c := fbColDate; c < fbColNum; c++ {
		cr := rasm.Pixels(fbColumnX(n, l, c)+l.colPad, t.Min.Y, l.colW[c]-2*l.colPad, t.Dy())
		if shown[c] && l.colW[c] > 0 {
			n.caption.Paint(rd, cr, details[c], rd.Theme.FileText, columnInfo(c).align, 0)
		}
	}
}

// fbDrawHint displays an empty, filtered or error message in the first free tile.
func fbDrawHint(rd *rasm.Renderer, n *Filelist, l *fbLayout) {
	f := n.browser
	if msg := f.ConfirmText(); msg != "" {
		h := l.tileH
		rd.Fill(float32(n.X), float32(n.Y+n.H-h), float32(n.W), float32(h), colors.Shade(rd.Theme.FileBack, 11))
		n.caption.PaintAt(
			rd,
			float32(n.X+rd.Unit()),
			float32(n.Y+n.H-h)+0.7*float32(rd.Unit()),
			msg,
			rd.Theme.FileText,
			false,
		)

		return
	}

	onlyParent := len(f.vis) == 1 && f.entryAt(0).Kind == FBKindParent
	if len(f.vis) > 0 && (!onlyParent || f.Err == "") {
		return
	}

	t := fbTileRect(n, l, len(f.vis))
	c := rd.Theme.FileText

	if f.search == "" {
		colors.ScaleAlpha(0.5, &c)
	}

	msg := "No items"
	if f.Err != "" {
		msg = f.Err
	} else if f.search != "" {
		msg = "No results match the search filter"
	}

	n.caption.PaintAt(rd, float32(t.Min.X+rd.Unit()), float32(t.Min.Y)+0.7*float32(rd.Unit()), msg, c, false)
}

// fbDrawColumnHeader draws the fixed header last.
func fbDrawColumnHeader(rd *rasm.Renderer, n *Filelist, l *fbLayout) {
	f := n.browser
	back := colors.Shade(rd.Theme.FileBack, 11)
	div := colors.Shade(rd.Theme.FileBack, -10)
	divc, tc := colors.RGBA(div), colors.RGBA(rd.Theme.FileText)
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(l.headerH), back)

	dividerPad := 0.2 * float32(l.headerH)
	for c := range fbColNum {
		if l.colW[c] <= 0 {
			continue
		}

		sx := fbColumnX(n, l, c)
		if f.sort == columnInfo(c).sort { // the active sort triangle, 't' when inverted
			dir := byte('v')
			if f.invert {
				dir = 't'
			}

			rd.Tria(float32(sx+l.colW[c])-0.3*float32(rd.Unit())-float32(l.colPad)/2.0,
				float32(n.Y)+float32(l.headerH)*0.5, dir, tc, 0)
		}

		hr := rasm.Pixels(sx+l.colPad, n.Y+l.borderY, l.colW[c]-2*l.colPad, l.headerH-l.borderY)
		name := columnInfo(c).name

		if c == fbColDate && text.PlainWidth(rd, name)+0.6*float32(rd.Unit()) > float32(hr.Dx()) {
			name = "Date"
		}

		if f.sort == columnInfo(c).sort {
			hr.Max.X = max(hr.Min.X, hr.Max.X-int(0.6*float32(rd.Unit())))
		}

		n.caption.Paint(rd, hr, name, rd.Theme.FileText, rasm.AlignLeft, 0)

		if c != fbColName {
			rd.R.Line(float32(sx-1), float32(n.Y)+dividerPad, float32(sx-1),
				float32(n.Y+l.headerH)-dividerPad, 1, divc)
		}
	}

	rd.R.Line(float32(n.X), float32(n.Y)+0.5, float32(n.X+n.W), float32(n.Y)+0.5, 1, divc)
	rd.R.Line(float32(n.X), float32(n.Y+l.headerH)-0.5, float32(n.X+n.W),
		float32(n.Y+l.headerH)-0.5, 1, divc)
}

// DrawTree paints visible entries beneath a fixed header.
func (w *Filelist) DrawTree(rd *rasm.Renderer) {
	l := fbListLayout(rd, w)

	first := max(0, (w.Scroll-l.padTop)/l.itemH)
	rows := fbViewH(w, &l)/l.itemH + 2
	v := fbViewRect(w, &l)
	rd.ClipPush(v.Min.X, v.Min.Y, v.Dx(), v.Dy()) // the header draws its own back
	fbDrawBackground(rd, w, &l, first, rows)

	for i := first; i < len(w.browser.vis) && i < first+rows; i++ {
		fbDrawRow(rd, w, &l, i)
	}

	fbDrawHint(rd, w, &l)
	rd.ClipPop()
	fbDrawColumnHeader(rd, w, &l)

	if fbHasScroller(w, &l) {
		track, thumb := fbScrollerRects(w, &l)
		alpha := 0

		if w.browser.scrollerHot || w.DragMode == 1 {
			alpha = 255
		}

		alpha = scalar.IRound(rd.Tween("scroll", float32(alpha), rd.Theme.Motion.Hover))
		rd.ScrollerDraw(track, thumb, alpha, w.DragMode == 1)
	}
}

// Reveal scrolls just enough to bring row i into view.
func (w *Filelist) Reveal(i int) {
	l := fbListLayout(rasm.RendererOf(w), w)
	y := l.padTop + i*l.itemH
	vh := max(l.itemH, fbViewH(w, &l))

	if y < w.Scroll {
		w.Scroll = y
	} else if y+l.itemH > w.Scroll+vh {
		w.Scroll = y + l.itemH - vh
	}

	w.Scroll = scalar.Clamp(w.Scroll, 0, fbMaxScroll(w, &l))
	w.Invalidate()
}

// -- list input --------------------------------------------------------

func fbEndRename(n *Filelist) {
	ctx := n.Ctx()
	if n.Edit != nil && ctx != nil && ctx.Focus == &n.Base {
		ctx.FocusNode(nil)
	}
}

func fbPressHeader(n *Filelist, l *fbLayout, e *input.Event) int {
	f := n.browser
	c := fbColumnAt(n, l, e.X)

	if c >= 0 {
		f.invert = f.sort == columnInfo(c).sort && !f.invert
		f.sort = columnInfo(c).sort
		f.filterSort()
	}

	return 1
}

// Press ends renaming and handles selection, sorting or scrollbar input.
func (w *Filelist) Press(e *input.Event) int {
	f := w.browser
	l := fbListLayout(rasm.RendererOf(w), w)
	fbEndRename(w)

	w.DragMode = 0
	if f.scrollerHot && fbHasScroller(w, &l) && e.Y >= w.Y+l.headerH {
		return w.pressScroller(&l, e)
	}

	if e.Y < w.Y+l.headerH {
		return fbPressHeader(w, &l, e)
	}

	i := fbRowAt(w, &l, e.Y)
	if i >= 0 {
		f.ClickSelect(i, e.Mods)

		return 1
	}

	f.SelectNone() // empty space deselects

	f.active = -1

	w.Invalidate()

	return 1
}

// Dbl opens an entry or repeats a header press.
func (w *Filelist) Dbl(e *input.Event) int {
	f := w.browser
	l := fbListLayout(rasm.RendererOf(w), w)
	i := fbRowAt(w, &l, e.Y)

	if e.Y < w.Y+l.headerH || w.DragMode == 1 || i < 0 {
		if e.Y < w.Y+l.headerH { // a header click toggles again
			return w.Press(e)
		}

		return 1
	}

	if !f.entryAt(i).Sel {
		f.ClickSelect(i, 0)
	}

	f.OpenEntry(i)

	return 1
}

// Drag updates the scroll offset during a scrollbar drag.
func (w *Filelist) Drag(e *input.Event) int {
	l := fbListLayout(rasm.RendererOf(w), w)
	vh := max(1, fbViewH(w, &l))

	if w.DragMode != 1 {
		return 0
	}

	w.Scroll = scalar.Clamp(int(float64(w.dragOrig)+float64(e.Dy)*float64(fbContentH(w, &l))/float64(vh)), 0,
		fbMaxScroll(w, &l))
	w.Invalidate()

	return 1
}

// Release ends scrollbar dragging and requests a redraw.
func (w *Filelist) Release(e *input.Event) int {
	w.DragMode = 0
	w.Invalidate()

	return 1
}

// fbScrollerEdge is the left edge of the strip the scroller can cover.
func fbScrollerEdge(n *Filelist) int {
	rd := rasm.RendererOf(n)

	return n.X + n.W - int(0.45*float32(rd.Unit())+2*rd.Px()) - int(0.3*float32(rd.Unit()))
}

func fbDirtyRow(n *Filelist, l *fbLayout, i int) {
	ctx := n.Ctx()
	v := fbViewRect(n, l)
	y := fbTileRect(n, l, i).Min.Y - l.borderY

	if ctx != nil && i >= 0 {
		ctx.DirtyRect(
			image.Rectangle{Min: image.Pt(n.X, max(y, v.Min.Y)), Max: image.Pt(n.X+n.W, min(y+l.itemH, v.Max.Y))},
		)
	}
}

func fbDirtyScroller(n *Filelist, l *fbLayout) {
	ctx := n.Ctx()
	v := fbViewRect(n, l)

	if ctx != nil {
		ctx.DirtyRect(image.Rectangle{Min: image.Pt(fbScrollerEdge(n), v.Min.Y), Max: v.Max})
	}
}

// fbSetHover redraws only the affected rows and scroller.
func fbSetHover(n *Filelist, l *fbLayout, hot int, onScroller bool) {
	f := n.browser
	if hot != n.Hot {
		fbDirtyRow(n, l, n.Hot)
		fbDirtyRow(n, l, hot)

		n.Hot = hot
	}

	if onScroller != f.scrollerHot {
		fbDirtyScroller(n, l)

		f.scrollerHot = onScroller
	}
}

func fbListMove(n *Filelist, e *input.Event) int {
	l := fbListLayout(rasm.RendererOf(n), n)
	onScroller := fbHasScroller(n, &l) && e.Y >= n.Y+l.headerH && e.X >= fbScrollerEdge(n)
	hot := -1

	if !onScroller {
		hot = fbRowAt(n, &l, e.Y)
	}

	fbSetHover(n, &l, hot, onScroller)

	return 0
}

// Leave clears row and scrollbar hover highlights.
func (w *Filelist) Leave() int {
	l := fbListLayout(rasm.RendererOf(w), w)
	fbSetHover(w, &l, -1, false)

	return 0
}

// Wheel scrolls two rows per step and returns zero at a blocked edge.
func (w *Filelist) Wheel(e *input.Event) int {
	if e.Shift() {
		return 0
	}

	l := fbListLayout(rasm.RendererOf(w), w)
	ns := scalar.Clamp(w.Scroll-e.Delta*l.itemH*fbWheelRows, 0, fbMaxScroll(w, &l))

	if ns == w.Scroll {
		return 0
	}

	w.Scroll = ns
	w.Invalidate() // first, so the hover rows below merge into it
	fbListMove(w, e)

	return 1
}

// Key routes keystrokes to the rename field while editing.
func (w *Filelist) Key(e *input.Event) int {
	return textfield.EditKey(&w.Base, w.Edit, e)
}

// FinishEdit applies a confirmed nonempty rename and clears the edit row.
func (w *Filelist) FinishEdit(confirm bool) {
	f := w.browser
	i := w.RenameRow

	w.RenameRow = -1

	if confirm && w.Edit != nil && w.Edit.Text != "" {
		f.Rename(i, w.Edit.Text)
	}

	w.Invalidate()
}

// CursorAt requests a text cursor only during renaming.
func (w *Filelist) CursorAt(x, y int) int {
	if w.Edit != nil {
		return input.CursorText
	}

	return input.CursorDefault
}

// Layout returns the pixel size of a 16 by 8 UI unit listing.
func (w *Filelist) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 16 * rd.LayoutUnit(), 8 * rd.LayoutUnit()
}

// Placed clamps the scroll offset to the visible listing.
func (w *Filelist) Placed(rd *rasm.Renderer) {
	l := fbListLayout(rd, w)

	w.Scroll = scalar.Clamp(w.Scroll, 0, fbMaxScroll(w, &l))
	if ctx := w.Ctx(); w.Edit != nil && (ctx == nil || ctx.Focus != &w.Base) {
		w.PlaceIME(rd)
	}
}

// View returns the first row, visible row count and total row count for axis zero.
func (w *Filelist) View(axis int) (first, visible, total int) {
	l := fbListLayout(rasm.RendererOf(w), w)
	if axis == 0 {
		return w.Scroll / max(1, l.itemH), fbViewH(w, &l) / max(1, l.itemH),
			len(w.browser.vis)
	}

	return 0, 1, 1
}

// SetView scrolls axis zero to a row, clamped to the listing bounds.
func (w *Filelist) SetView(axis, first int) {
	l := fbListLayout(rasm.RendererOf(w), w)
	if axis == 0 {
		w.Scroll = scalar.Clamp(first*l.itemH, 0, fbMaxScroll(w, &l))
		w.Invalidate()
	}
}

// PointerMove tracks row and scrollbar hover.
func (w *Filelist) PointerMove(e *input.Event) int {
	return fbListMove(w, e)
}

// Metadata identifies the interactive directory listing.
func (w *Filelist) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "filelist", Flags: rasm.FlagInteractive}
}

func (w *Filelist) pressScroller(l *fbLayout, e *input.Event) int {
	f := w.browser

	f.scrollerHot = true

	track, thumb := fbScrollerRects(w, l)
	vh := max(1, fbViewH(w, l))

	if e.Y < thumb.Min.Y || e.Y >= thumb.Max.Y {
		t := float32(e.Y-track.Min.Y) / float32(vh) * float32(fbContentH(w, l))

		w.Scroll = scalar.Clamp(int(t-float32(vh)*0.5), 0, fbMaxScroll(w, l))
	}

	w.DragMode = 1
	w.dragOrig = w.Scroll
	w.Invalidate()

	return 1
}

func fbActCancel(f *Browser, mods int) {
	if f.OnCancel != nil {
		f.OnCancel()
	}
}

func fbActParent(f *Browser, mods int) {
	f.GoParent()
}

func fbActBack(f *Browser, mods int) {
	f.GoBack()
}

func fbActForward(f *Browser, mods int) {
	f.GoForward()
}

func fbActRefresh(f *Browser, mods int) {
	f.Reload()
}

func fbActNewFolder(f *Browser, mods int) {
	f.CreateFolder()
}

func fbActRename(f *Browser, mods int) {
	f.fbRenameBegin(f.active)
}

func fbActActivate(f *Browser, mods int) {
	fbActivate(f)
}

func fbActBookmark(f *Browser, mods int) {
	f.fbBookmarkDir()
}

func fbActHidden(f *Browser, mods int) {
	f.hidden = !f.hidden
	if f.OnHidden != nil {
		f.OnHidden(f.hidden)
	}

	f.filterSort()
}

func fbActUp(f *Browser, mods int) {
	to := 0
	if f.active >= 0 {
		to = f.active - 1
	}

	f.Walk(to, mods)
}

func fbActDown(f *Browser, mods int) {
	to := 0
	if f.active >= 0 {
		to = f.active + 1
	}

	f.Walk(to, mods)
}

func fbActHome(f *Browser, mods int) {
	f.Walk(0, mods)
}

func fbActEnd(f *Browser, mods int) {
	f.Walk(len(f.vis)-1, mods)
}

func fbActPageUp(f *Browser, mods int) {
	to := max(f.active, 0)
	f.Walk(to-f.fbPageRows(), mods)
}

func fbActPageDown(f *Browser, mods int) {
	to := max(f.active, 0)
	f.Walk(to+f.fbPageRows(), mods)
}

// SelectAll selects or clears eligible entries, including folders in directory mode.
func (f *Browser) SelectAll(on bool) {
	for i := 0; f.Multiple && i < len(f.vis); i++ {
		v := f.entryAt(i)

		v.Sel = on && v.Kind != FBKindParent &&
			(f.directoriesOnly || v.Kind == FBKindFile)
	}

	f.invalidateList()
}

func fbActSelectAll(f *Browser, mods int) {
	f.SelectAll(true)
}

func fbActDeselectAll(f *Browser, mods int) {
	f.SelectAll(false)
}

// Keymap dispatches a browser shortcut and returns 1 if handled.
func (f *Browser) Keymap(e *input.Event) int {
	mods := e.Mods & (input.Ctrl | input.Alt)
	if f.confirm != "" && (!input.KeysymIs(e.Keysym, "Delete") || f.fbFieldText() != f.armedName) {
		f.fbConfirmCancel()

		if input.KeysymIs(e.Keysym, "Escape") {
			return 1
		}
	}

	for _, k := range KeymapTable() {
		if mods == k.Mods && input.KeysymIs(e.Keysym, k.Keysym) {
			k.fn(f, e.Mods)

			return 1
		}
	}

	return 0
}

// -- navigation and history --------------------------------------------

func fbHistoryPush(stack []string, dir string, limit int) []string {
	if limit > 0 && len(stack) >= limit {
		drop := len(stack) - limit + 1
		clear(stack[:drop])

		stack = stack[drop:]
	}

	return append(stack, dir)
}

// Dir returns the current directory with its trailing separator.
func (f *Browser) Dir() string {
	return f.dir
}

// CanGoBack reports whether there is an earlier directory.
func (f *Browser) CanGoBack() bool {
	return len(f.back) > 0
}

// CanGoForward reports whether there is a later directory.
func (f *Browser) CanGoForward() bool {
	return len(f.fwd) > 0
}

// HistoryFree clears both directory history stacks.
func (f *Browser) HistoryFree() {
	f.back = nil
	f.fwd = nil
}

// GoBack visits the preceding directory in the history.
func (f *Browser) GoBack() {
	f.fbHistoryStep(&f.back, &f.fwd)
}

// GoForward revisits the next directory after going back.
func (f *Browser) GoForward() {
	f.fbHistoryStep(&f.fwd, &f.back)
}

// Navigate changes directories and optionally updates navigation history.
func (f *Browser) Navigate(dirIn string, history bool) {
	dir := dirIn
	if dir == "" {
		dir = "."
	}

	dir = PathNormalize(dir)
	f.confirm = ""
	dir = PathSlashEnsure(dir)

	if !PathIsDir(dir) { // keep the current folder
		if f.OnNavigate != nil {
			f.OnNavigate(false)
		}

		return
	}

	if history && f.dir != "" && dir != f.dir {
		f.back = fbHistoryPush(f.back, f.dir, f.HistoryLimit)
		f.fwd = nil
	}

	f.dir = dir
	f.readDir()

	f.filterSort()

	if f.List != nil {
		f.List.ResetView()
	}

	for _, views := range f.places.views {
		for view := range views {
			view.Invalidate()
		}
	}

	if f.OnNavigate != nil {
		f.OnNavigate(true)
	}
}

// GoParent visits the parent directory when one exists.
func (f *Browser) GoParent() {
	if p, ok := PathParent(f.dir); ok {
		f.Navigate(p, true)
	}
}

// Reload rescans the current directory.
func (f *Browser) Reload() {
	active, anchor := f.fbRowName(f.active), f.fbRowName(f.anchor)
	f.readDir()
	f.fbFilterSortKeep(active, anchor)
}

// -- new folder, rename, delete ----------------------------------------

// CreateFolder creates an untitled directory with a numeric suffix if needed.
func (f *Browser) CreateFolder() {
	name := "untitled"

	p := PathJoin(f.dir, name)
	for i := 1; PathExists(p) && i < 1000; i++ {
		name = fmt.Sprintf("untitled.%03d", i)
		p = PathJoin(f.dir, name)
	}

	if !fbOSMkdir(p) {
		f.Err = "Could not create new folder"
		f.invalidateList()

		return
	}

	f.Reload()
	f.fbSelectByName(name)
	f.fbRenameBegin(f.active)
}

// Rename rejects path separators and existing names.
func (f *Browser) Rename(i int, name string) bool {
	e := f.entryAt(i)
	if e == nil || name == e.Name {
		return false
	}

	from := PathJoin(f.dir, e.Name)
	to := PathJoin(f.dir, name)
	invalid := name == "." || !filepath.IsLocal(name) || filepath.Base(name) != name

	if invalid || RenameTo(from, to) != nil {
		f.Err = fmt.Sprintf("Could not rename \"%s\"", e.Name)
		f.invalidateList()

		return false
	}

	f.Reload()
	f.fbSelectByName(name)

	return true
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

// Delete requires a second call on the same entry and removes symlinks without following them.
func (f *Browser) Delete(i int) bool {
	e := f.entryAt(i)
	if e == nil || e.Kind == FBKindParent {
		return false
	}

	p := PathJoin(f.dir, e.Name)
	if f.confirm != p {
		f.confirm = p
		f.armedName = f.fbFieldText()
		f.Err = ""
		f.invalidateList()

		return false
	}

	f.confirm = ""
	if err := os.Remove(p); err != nil {
		f.Err = fmt.Sprintf("Could not delete \"%s\": %s", e.Name, fbErrReason(err))
		f.invalidateList()

		return false
	}

	f.Reload()

	return true
}

// ConfirmText is the status line of an armed delete.
func (f *Browser) ConfirmText() string {
	if f.confirm == "" {
		return ""
	}

	return fmt.Sprintf("Press Delete again to permanently delete \"%s\" (Esc cancels)", PathBasename(f.confirm))
}

// OpenEntry enters a folder or submits a file on double click.
func (f *Browser) OpenEntry(i int) {
	e := f.entryAt(i)
	if e == nil || e.Kind == FBKindFile {
		if f.OnSubmit != nil {
			f.OnSubmit()
		}

		return
	}

	p := f.dir
	if e.Kind == FBKindParent {
		if parent, ok := PathParent(p); ok {
			p = parent
		}
	} else {
		p = PathJoin(f.dir, e.Name)
	}

	f.Navigate(p, true)
}

// fbActivate is Return: a selected folder opens, else execute.
func fbActivate(f *Browser) {
	a := f.entryAt(f.active)
	if a != nil && a.Sel && a.Kind != FBKindFile && !f.directoriesOnly {
		f.OpenEntry(f.active)
	} else if f.OnSubmit != nil {
		f.OnSubmit()
	}
}

// VisibleCount returns the number of rows after filtering.
func (f *Browser) VisibleCount() int {
	return len(f.vis)
}

// EntriesFree clears the directory entries and visible rows.
func (f *Browser) EntriesFree() {
	if f.List != nil && f.List.RenameRow >= 0 {
		f.List.cancelRename()
	}

	f.all = nil
	f.vis = nil
	f.active, f.anchor = -1, -1
	f.confirm = ""
}

// VisEntry returns a snapshot of visible row i or nil if out of range.
func (f *Browser) VisEntry(i int) *FBEntry {
	e := f.entryAt(i)
	if e == nil {
		return nil
	}

	return new(*e)
}

// EntryDetails formats and caches the icon, date and size for visible row i.
func (f *Browser) EntryDetails(i int) (icon icons.Icon, date, size string) {
	e := f.entryAt(i)
	if e == nil {
		return icons.Icon{}, "", ""
	}

	if e.hasDetails {
		return e.icon, e.date, e.sizeStr
	}

	switch {
	case e.Kind == FBKindFile:
		icon = FileIcon(e.Name)
	case e.Kind == FBKindDir && e.Link:
		icon = icons.FolderRedirect()
	case e.Kind == FBKindParent:
		icon = icons.FileParent()
	default:
		icon = icons.FileFolder()
	}

	e.icon = icon
	if e.Kind != FBKindParent {
		e.date = f.fbFormatDatetime(e.Mtime)
	}

	if e.Kind == FBKindFile {
		e.sizeStr = StrFormatByteUnit(e.Size, true)
	}

	e.hasDetails = true

	return e.icon, e.date, e.sizeStr
}

// Active returns the active row or -1 without a current entry.
func (f *Browser) Active() int {
	return f.active
}

// Anchor returns the start of the selection range or -1 without an anchor.
func (f *Browser) Anchor() int {
	return f.anchor
}

// Search returns the current search text.
func (f *Browser) Search() string {
	return f.search
}

// SetDirectoriesOnly limits the listing to folders when enabled.
func (f *Browser) SetDirectoriesOnly(on bool) {
	f.directoriesOnly = on
	f.filterSort()
}

// SetShowHidden includes or excludes hidden entries.
func (f *Browser) SetShowHidden(show bool) {
	f.hidden = show
	f.filterSort()
}

// Sort returns the current sort column.
func (f *Browser) Sort() FBSort {
	return f.sort
}

// SetSort orders the listing by the nearest supported column.
func (f *Browser) SetSort(order FBSort) {
	f.sort = scalar.Clamp(order, FBSortAlpha, FBSortSize)
	f.filterSort()
}

// Invert reports whether the order is reversed.
func (f *Browser) Invert() bool {
	return f.invert
}

// SetInvert reverses the sort order when enabled.
func (f *Browser) SetInvert(on bool) {
	f.invert = on
	f.filterSort()
}

// SetFilter selects the nearest available filter and updates the listing.
func (f *Browser) SetFilter(index int) {
	f.filter = scalar.Clamp(index, 0, max(0, len(f.filters)-1))
	f.filterSort()
}

// ShowHidden reports whether the browser includes hidden entries.
func (f *Browser) ShowHidden() bool {
	return f.hidden
}

// FilterIndex returns the selected filter index or zero without a selector.
func (f *Browser) FilterIndex() int {
	return f.filter
}

// CountSelected returns the selection count and last selected row, excluding ".." and optionally folders.
func (f *Browser) CountSelected(filesOnly bool) (count, last int) {
	last = -1

	for i := range len(f.vis) {
		e := f.entryAt(i)
		if !e.Sel || e.Kind == FBKindParent || (filesOnly && e.Kind != FBKindFile) {
			continue
		}

		count++

		last = i
	}

	return count, last
}

// SelectNone clears the selection.
func (f *Browser) SelectNone() {
	for i := range f.all {
		f.all[i].Sel = false
	}
}

// SetSearch stores the search text and refreshes the visible entries.
func (f *Browser) SetSearch(v string) {
	f.search = v
	f.filterSort()
}

// SetFilters applies the first filter and returns the labels for a selector.
func (f *Browser) SetFilters(v []string) []string {
	f.filters = make([]FBFilter, len(v))

	labels := make([]string, len(v))

	for i, s := range v {
		f.filters[i] = ParseFilter(s)
		labels[i] = f.filters[i].Label
	}

	f.SetFilter(0)

	return labels
}

// ClickSelect selects a row, toggles it with Ctrl or extends from the anchor with Shift.
func (f *Browser) ClickSelect(i, mods int) {
	f.confirm = ""

	e := f.entryAt(i)

	if e == nil {
		return
	}

	multi := f.Multiple && e.Kind != FBKindParent

	switch {
	case multi && mods&input.Shift != 0 && f.anchor >= 0:
		if mods&input.Ctrl == 0 {
			f.SelectNone()
		}

		f.fbSelectRange(i)
	case multi && mods&input.Ctrl != 0:
		e.Sel = !e.Sel
		f.anchor = i
	default:
		f.SelectNone()

		e.Sel = true
		f.anchor = i
	}

	f.active = i
	f.invalidateList()

	if e.Sel && e.Kind == FBKindFile && !f.directoriesOnly && f.OnSelect != nil {
		f.OnSelect(e.Name)
	}
}

// Walk moves the active row and extends the selection with Shift.
func (f *Browser) Walk(to, mods int) {
	if len(f.vis) == 0 {
		return
	}

	to = scalar.Clamp(to, 0, len(f.vis)-1)

	extend := f.Multiple && mods&input.Shift != 0

	if extend && f.anchor < 0 {
		f.anchor = max(f.active, 0)
	}

	m := 0
	if extend {
		m = input.Shift
	}

	f.ClickSelect(to, m) // Shift keeps the anchor
	f.reveal(to)
}

// Places returns the shortcuts shared by this browser's menus.
func (f *Browser) Places() *FBPlaces {
	return &f.places
}

func (cat FBCategory) valid() bool {
	return cat >= 0 && cat < FBCatNum
}

// Len returns the number of shortcuts, treating invalid categories as empty.
func (f *FBPlaces) Len(cat FBCategory) int {
	if !cat.valid() {
		return 0
	}

	return len(f.items[cat])
}

// At returns a copy of the shortcut or the zero value for an invalid category or index.
func (f *FBPlaces) At(cat FBCategory, i int) FBPlace {
	if i < 0 || i >= f.Len(cat) {
		return FBPlace{}
	}

	return f.items[cat][i]
}

// Remove removes the indexed place from its category.
func (f *FBPlaces) Remove(cat FBCategory, i int) {
	if i < 0 || i >= f.Len(cat) {
		return
	}

	f.items[cat] = slices.Delete(f.items[cat], i, i+1)
	f.placesChanged(cat)
}

// RemoveAndSave updates bound menus only after the bookmarks file is saved.
func (f *FBPlaces) RemoveAndSave(cat FBCategory, i int) error {
	if i < 0 || i >= f.Len(cat) {
		return nil
	}

	place := f.items[cat][i]

	f.items[cat] = slices.Delete(f.items[cat], i, i+1)

	if err := f.WriteBookmarks(); err != nil {
		f.items[cat] = slices.Insert(f.items[cat], i, place)

		return err
	}

	f.placesChanged(cat)

	return nil
}

// Add appends or inserts a place in sorted order, skipping duplicate paths.
func (f *FBPlaces) Add(cat FBCategory, path, label string, icon icons.Icon, sorted bool) {
	if !cat.valid() {
		return
	}

	p := fbPlacePath(path)
	if f.fbPlaceFind(cat, p) >= 0 {
		return
	}

	at := len(f.items[cat])
	for sorted && at > 0 && StrcasecmpNatural(f.items[cat][at-1].Path, p) > 0 {
		at--
	}

	f.fbPlaceInsert(cat, at, p, label, icon)
}

// ReadBookmarks treats a missing file as empty; other errors preserve entries and block saves.
func (f *FBPlaces) ReadBookmarks() error {
	var next FBPlaces

	if err := next.loadBookmarkFile(f.BookmarksPath); err != nil {
		f.bookmarksBad = true

		return err
	}

	f.bookmarksBad = false

	for _, cat := range [...]FBCategory{FBCatBookmarks, FBCatRecent} {
		f.items[cat] = next.items[cat]
		f.placesChanged(cat)
	}

	return nil
}

// WriteBookmarks replaces the bookmarks file by renaming a temporary file.
func (f *FBPlaces) WriteBookmarks() error {
	if f.BookmarksPath == "" {
		return nil
	}

	if f.bookmarksBad {
		return errors.New("bookmarks file was not fully read")
	}

	if err := os.MkdirAll(filepath.Dir(f.BookmarksPath), 0o750); err != nil {
		return err
	}

	var b strings.Builder

	for c := FBCatBookmarks; c <= FBCatRecent; c++ {
		b.WriteString(sectionName(c) + "\n")

		for _, p := range f.items[c] {
			if strings.ContainsAny(p.Path, "\r\n") {
				continue
			}

			if p.Label != fbPlaceDefaultLabel(p.Path) && !strings.ContainsAny(p.Label, "\r\n") {
				b.WriteString("!#!" + p.Label + "\n")
			}

			b.WriteString(p.Path + "\n")
		}
	}

	fp, err := os.CreateTemp(filepath.Dir(f.BookmarksPath), filepath.Base(f.BookmarksPath)+".tmp*")
	if err != nil {
		return err
	}

	tmp := fp.Name()

	_, err = fp.WriteString(b.String())
	if err == nil {
		err = fp.Chmod(0o644)
	}

	if cerr := fp.Close(); err == nil {
		err = cerr
	}

	if err == nil {
		err = rename.Replace(tmp, f.BookmarksPath)
	}

	if err != nil {
		_ = os.Remove(tmp)
	}

	return err
}

// SaveBookmarks writes the file and reports a failure on the browser.
func (f *Browser) SaveBookmarks() {
	if f.places.WriteBookmarks() != nil {
		f.Err = "Could not save bookmarks"
		f.invalidateList()
	}
}

// AddRecent moves the directory to the front and trims the list to its limit.
func (f *FBPlaces) AddRecent(dir string) {
	dir = fbPlacePath(dir)

	if old := f.fbPlaceFind(FBCatRecent, dir); old >= 0 {
		f.Remove(FBCatRecent, old)
	}

	f.fbPlaceInsert(FBCatRecent, 0, dir, "", sectionIcon(FBCatRecent))

	for f.RecentLimit > 0 && len(f.items[FBCatRecent]) > f.RecentLimit {
		f.Remove(FBCatRecent, len(f.items[FBCatRecent])-1)
	}
}

// Clear clears all categories.
func (f *FBPlaces) Clear() {
	for c := range f.items {
		f.clearPlaces(FBCategory(c))
	}
}

// Load reads system locations and bookmarks, using DefaultBookmarksPath when BookmarksPath is empty.
func (f *FBPlaces) Load() error {
	f.fbOSReadSystem()

	if f.BookmarksPath == "" {
		f.BookmarksPath = DefaultBookmarksPath()
	}

	return f.ReadBookmarks()
}

// Watch refreshes a view on category changes until it unsubscribes.
func (f *FBPlaces) Watch(cat FBCategory, view *rasm.Base) func() {
	if !cat.valid() || view == nil {
		return func() {}
	}

	if f.views[cat] == nil {
		f.views[cat] = make(map[*rasm.Base]struct{})
	}

	f.views[cat][view] = struct{}{}

	return func() { delete(f.views[cat], view) }
}

// readDir loads entries from the current directory.
func (f *Browser) readDir() {
	f.EntriesFree()

	f.Err = ""

	now := time.Now()

	f.today = now
	f.yesterday = now.Add(-24 * time.Hour)

	if !fbOSPathIsRoot(f.dir) {
		f.fbEntryAdd("..").Kind = FBKindParent
	}

	if !f.fbOSReadDir() {
		f.Err = "Cannot open directory"
	}
}

func (f *Browser) entryAt(i int) *FBEntry {
	if i >= 0 && i < len(f.vis) {
		return &f.all[f.vis[i]]
	}

	return nil
}

// filterSort rebuilds the visible rows using the current filters and sort order.
func (f *Browser) filterSort() {
	f.fbFilterSortKeep(f.fbRowName(f.active), f.fbRowName(f.anchor))
}

func (f *Browser) invalidateList() {
	if f.List != nil {
		f.List.Invalidate()
	}
}

func (f *Browser) fbPageRows() int {
	if f.List == nil {
		return 1
	}

	_, rows, _ := f.List.View(0)

	return max(1, rows-1)
}

// fbHistoryStep pops one history stack and pushes the current folder onto the other.
func (f *Browser) fbHistoryStep(from, to *[]string) {
	if len(*from) == 0 {
		return
	}

	*to = fbHistoryPush(*to, f.dir, f.HistoryLimit)

	d := (*from)[len(*from)-1]

	(*from)[len(*from)-1] = ""
	*from = (*from)[:len(*from)-1]

	f.Navigate(d, false)
}

func (f *Browser) fbSelectByName(name string) {
	for k := range len(f.vis) {
		if f.entryAt(k).Name == name {
			f.ClickSelect(k, 0)
			f.reveal(k)

			return
		}
	}
}

func (f *Browser) fbFieldText() string {
	if f.FieldText != nil {
		return f.FieldText()
	}

	return ""
}

// fbConfirmCancel drops an armed delete.
func (f *Browser) fbConfirmCancel() {
	if f.confirm != "" {
		f.confirm = ""
		f.invalidateList()
	}
}

// -- entries -----------------------------------------------------------

func fbSameDay(a, b time.Time) bool {
	al, bl := a.In(time.Local), b.In(time.Local)

	return al.Year() == bl.Year() && al.YearDay() == bl.YearDay()
}

// fbFormatDatetime uses today and yesterday for recent dates.
func (f *Browser) fbFormatDatetime(t time.Time) string {
	lt := t.In(time.Local)
	hm := lt.Format("15:04")

	if fbSameDay(lt, f.today) {
		return "Today " + hm
	}

	if fbSameDay(lt, f.yesterday) {
		return "Yesterday " + hm
	}

	return lt.Format("02 Jan 2006 15:04")
}

func (f *Browser) fbEntryAdd(name string) *FBEntry {
	f.all = append(f.all, FBEntry{Name: name})

	return &f.all[len(f.all)-1]
}

func (f *Browser) fbCmpEntries(ia, ib int) int {
	a, b := &f.all[ia], &f.all[ib]
	if a.Kind != b.Kind { // "..", then folders, then files
		return cmp.Compare(b.Kind, a.Kind)
	}

	var r int

	switch {
	case f.sort == FBSortTime && !a.Mtime.Equal(b.Mtime):
		r = b.Mtime.Compare(a.Mtime)
	case f.sort == FBSortSize && a.Size != b.Size:
		r = cmp.Compare(b.Size, a.Size)
	default:
		r = StrcasecmpNatural(a.Name, b.Name)
	}

	if f.invert {
		return -r
	}

	return r
}

// fbSortVisible keeps tied entries in their previous order.
func (f *Browser) fbSortVisible() {
	slices.SortStableFunc(f.vis, func(a, b int) int {
		return f.fbCmpEntries(a, b)
	})
}

func fbFold(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}

	return c
}

// fbSpecialMatch returns twice the class or escape length plus one for a match.
func fbSpecialMatch(p string, c byte) int {
	if len(p) == 0 {
		return 2
	}

	if p[0] == '\\' {
		if len(p) > 1 {
			m := 0
			if fbFold(p[1]) == c {
				m = 1
			}

			return 4 + m
		}

		return 2
	}

	negate := len(p) > 1 && (p[1] == '!' || p[1] == '^')
	q := 1

	if negate {
		q = 2
	}

	first := q
	m := false

	for q < len(p) && (p[q] != ']' || q == first) {
		if p[q] == '\\' && q+1 < len(p) {
			q++
		}

		hi := fbRangeEnd(p, q)
		if fbFold(p[q]) <= c && c <= fbFold(p[hi]) {
			m = true
		}

		q = hi + 1
	}

	if q < len(p) && p[q] == ']' {
		rc := 0
		if m != negate {
			rc = 1
		}

		return (q+1)*2 + rc
	}

	if c == '[' {
		return 3
	}

	return 2
}

func (f *Browser) fbMatchesFilter(e *FBEntry) bool {
	fi := f.FilterIndex()
	if e.Kind != FBKindFile || len(f.filters) == 0 || fi < 0 || fi >= len(f.filters) {
		return true
	}

	flt := &f.filters[fi]

	matched := len(flt.Pats) == 0
	for i := 0; i < len(flt.Pats) && !matched; i++ {
		matched = GlobMatch(flt.Pats[i], e.Name)
	}

	return matched
}

// fbEntryVisible applies the active filters and an optional wildcard search.
func (f *Browser) fbEntryVisible(e *FBEntry, pat string) bool {
	return e.Kind == FBKindParent ||
		((!e.Hidden || f.ShowHidden()) &&
			(!f.directoriesOnly || e.Kind == FBKindDir) &&
			(pat == "" || GlobMatch(pat, e.Name)) && f.fbMatchesFilter(e))
}

// fbRowName is the name of the entry at visible row i, "" without one.
func (f *Browser) fbRowName(i int) string {
	if i < 0 || i >= len(f.vis) || f.vis[i] >= len(f.all) {
		return ""
	}

	return f.all[f.vis[i]].Name
}

// fbRowOf is the visible row of the named entry, -1 when it is not shown.
func (f *Browser) fbRowOf(name string) int {
	for k := range len(f.vis) {
		if name != "" && f.entryAt(k).Name == name {
			return k
		}
	}

	return -1
}

// fbFilterSortKeep tracks the active row and anchor by name, clearing missing entries.
func (f *Browser) fbFilterSortKeep(active, anchor string) {
	var originalName string

	if f.List != nil {
		originalName = f.fbRowName(f.List.RenameRow)
	}

	pat := ""
	if f.search != "" {
		pat = SearchPattern(f.search)
	}

	f.vis = make([]int, 0, len(f.all))

	for i := range f.all {
		shown := f.fbEntryVisible(&f.all[i], pat)

		f.all[i].Sel = f.all[i].Sel && shown

		if shown {
			f.vis = append(f.vis, i)
		}
	}

	f.fbSortVisible()

	f.active = f.fbRowOf(active)
	f.anchor = f.fbRowOf(anchor)

	if f.List != nil {
		f.List.Relayout()
	}

	if originalName != "" {
		f.List.RenameRow = f.fbRowOf(originalName)
		if f.List.RenameRow < 0 {
			f.List.cancelRename()
		}
	}

	f.invalidateList()
}

func (w *Filelist) cancelRename() {
	if ctx := w.Ctx(); ctx != nil && ctx.Focus == &w.Base {
		ctx.EndEdit(false)
	}

	w.RenameRow = -1
	w.ClearEdit()
}

func (f *Browser) fbRenameBegin(i int) {
	e := f.entryAt(i)
	if e == nil || e.Kind == FBKindParent || f.List == nil {
		return
	}

	f.List.BeginRename(i, e.Name)
}

func fbRangeEnd(p string, q int) int {
	hi := q
	if q+1 < len(p) && p[q+1] == '-' && q+2 < len(p) && p[q+2] != ']' {
		hi = q + 2
		if p[hi] == '\\' && hi+1 < len(p) {
			hi++
		}
	}

	return hi
}

func (f *Browser) fbSelectRange(i int) {
	for k := min(f.anchor, i); k <= max(f.anchor, i); k++ {
		v := f.entryAt(k)
		if v == nil {
			continue
		}

		v.Sel = v.Sel || v.Kind != FBKindParent
	}
}

func fbOSSep() byte {
	return os.PathSeparator
}

func fbOSIsSep(c byte) bool {
	return os.IsPathSeparator(c)
}

// fbOSRootLen returns the drive prefix length, zero on POSIX.
func fbOSRootLen(p string) int {
	return len(filepath.VolumeName(p))
}

func fbOSPathIsAbsolute(p string) bool {
	return filepath.IsAbs(p)
}

func fbOSPathIsRoot(p string) bool {
	v := fbOSRootLen(p)

	return len(p) == v+1 && fbOSIsSep(p[v])
}

func fbOSGetcwd() (string, bool) {
	dir, err := os.Getwd()

	return dir, err == nil
}

// fbOSMkdir creates one directory level with mode 0777 before applying the umask.
func fbOSMkdir(p string) bool {
	return os.Mkdir(p, 0o750) == nil
}

// fbPathAbsolute expands the home directory and resolves relative paths.
func fbPathAbsolute(p string) string {
	if len(p) > 0 && p[0] == '~' && (len(p) == 1 || fbOSIsSep(p[1])) {
		if home := os.Getenv("HOME"); home != "" {
			p = home + p[1:]
		}
	}

	if !fbOSPathIsAbsolute(p) {
		if cwd, ok := fbOSGetcwd(); ok {
			p = PathJoin(cwd, p)
		}
	}

	return p
}

// fbOSReadDir reads entries synchronously, following links for metadata but retaining link identity.
func (f *Browser) fbOSReadDir() bool {
	d, err := os.Open(f.dir)
	if err != nil {
		return false
	}

	defer func() { _ = d.Close() }()

	names, err := d.Readdirnames(-1)
	if err != nil && !errors.Is(err, io.EOF) {
		f.Err = "Error reading directory" // the listing keeps what was read
	}

	for _, name := range names {
		if name == "." || name == ".." {
			continue
		}

		full := PathJoin(f.dir, name)
		lst, lstErr := os.Lstat(full)
		lok := lstErr == nil
		st, ok := lst, lok

		if lok && lst.Mode()&os.ModeSymlink != 0 {
			var stErr error

			st, stErr = os.Stat(full)
			ok = stErr == nil
		}

		use := st
		if !ok {
			use = lst
		}

		e := f.fbEntryAdd(name)

		e.Hidden = name[0] == '.'
		e.Link = lok && lst.Mode()&os.ModeSymlink != 0

		if ok && st.IsDir() {
			e.Kind = FBKindDir
		} else {
			e.Kind = FBKindFile
		}

		e.Mtime = time.Unix(0, 0) // Missing entries use the Unix epoch.
		if ok || lok {
			e.Size = use.Size()
			// Store modification times in whole seconds.
			e.Mtime = time.Unix(use.ModTime().Unix(), 0)
		}
	}

	return true
}

func fbUserDirsForOS() []fbUserDir {
	dirs := []fbUserDir{
		{"XDG_DESKTOP_DIR", "Desktop", icons.Desktop()},
		{"XDG_DOCUMENTS_DIR", "Documents", icons.Documents()},
		{"XDG_DOWNLOAD_DIR", "Downloads", icons.Import()},
		{"XDG_VIDEOS_DIR", "Videos", icons.FileMovie()},
		{"XDG_PICTURES_DIR", "Pictures", icons.FileImage()},
		{"XDG_MUSIC_DIR", "Music", icons.FileSound()},
	}
	if runtime.GOOS == "darwin" {
		dirs[3] = fbUserDir{"", "Movies", icons.FileMovie()}
	}

	return dirs
}

func (f *FBPlaces) readUserDirs(home string) {
	xdg := XdgUserDirs(home)
	f.Add(FBCatSystem, home, "Home", icons.Home(), false)

	for _, d := range fbUserDirsForOS() {
		p, ok := xdg[d.xdgKey]
		if !ok || d.xdgKey == "" {
			p = PathJoin(home, d.name)
		}

		if PathIsDir(p) {
			f.Add(FBCatSystem, p, d.name, d.icon, false)
		}
	}
}

// dirPrefix matches prefixes ending at a directory boundary.
func dirPrefix(a, b string) bool {
	return strings.HasPrefix(a, b) && (len(a) == len(b) || a[len(b)] == '/')
}

func mountOctal(s string) bool {
	for i := range 3 {
		if s[i] < '0' || s[i] > '7' {
			return false
		}
	}

	return true
}

// readVolumes lists device mounts excluding boot, EFI and snap loops, or /Volumes on macOS and / on other BSDs.
func (f *FBPlaces) readVolumes() bool {
	found := false

	switch runtime.GOOS {
	case "linux":
		data, err := os.ReadFile("/proc/mounts")
		if err != nil {
			return false
		}

		for line := range strings.SplitSeq(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}

			fsname, dir := fields[0], MountUnescape(fields[1])
			if dirPrefix(dir, "/boot") || dirPrefix(dir, "/efi") ||
				!dirPrefix(fsname, "/dev") || strings.HasPrefix(fsname, "/dev/loop") {
				continue
			}

			f.Add(FBCatVolumes, dir, "", icons.DiskDrive(), true)

			found = true
		}
	case "darwin":
		d, err := os.Open("/Volumes")
		if err == nil {
			defer func() { _ = d.Close() }()

			names, _ := d.Readdirnames(-1)
			for _, name := range names {
				if name == "" || name[0] == '.' {
					continue
				}

				f.Add(FBCatVolumes, PathJoin("/Volumes", name), name, icons.DiskDrive(), true)

				found = true
			}
		}
	}

	return found
}

func (f *FBPlaces) loadBookmarkFile(path string) error {
	if path == "" {
		return nil
	}

	fp, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	defer func() { _ = fp.Close() }()

	sc := bufio.NewScanner(fp)
	sc.Buffer(make([]byte, 4096), 1<<20)

	cat := -1
	label := ""

	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == sectionName(FBCatBookmarks):
			cat = int(FBCatBookmarks)
		case line == sectionName(FBCatRecent):
			cat = int(FBCatRecent)
		case strings.HasPrefix(line, "!#!"): // the label of the next path
			label = line[3:]
		case cat >= 0 && line != "":
			if PathIsDir(line) { // paths that are gone are skipped
				f.Add(FBCategory(cat), line, label, sectionIcon(FBCategory(cat)), false)
			}

			label = ""
		}
	}

	return sc.Err()
}

func (f *FBPlaces) fbOSReadSystem() {
	f.clearPlaces(FBCatSystem)
	f.clearPlaces(FBCatVolumes)

	if home := os.Getenv("HOME"); home != "" {
		f.readUserDirs(home)
	}

	if !f.readVolumes() {
		f.Add(FBCatVolumes, "/", "", icons.DiskDrive(), true)
	}
}

func (f *FBPlaces) fbPlaceFind(cat FBCategory, path string) int {
	return slices.IndexFunc(f.items[cat], func(p FBPlace) bool { return p.Path == path })
}

func fbPlacePath(path string) string {
	return PathSlashEnsure(PathStripSlash(filepath.FromSlash(path)))
}

func fbPlaceDefaultLabel(path string) string {
	if fbOSPathIsRoot(path) {
		return path
	}

	return PathBasename(path)
}

func (f *FBPlaces) clearPlaces(cat FBCategory) {
	if len(f.items[cat]) != 0 {
		f.items[cat] = nil
		f.placesChanged(cat)
	}
}

func (f *FBPlaces) placesChanged(cat FBCategory) {
	for view := range f.views[cat] {
		view.Relayout()
		view.Invalidate()
	}
}

func (f *FBPlaces) fbPlaceInsert(cat FBCategory, at int, path, label string, icon icons.Icon) {
	pl := FBPlace{Path: path, Icon: icon, Label: label}
	if label == "" {
		pl.Label = fbPlaceDefaultLabel(path)
	}

	f.items[cat] = slices.Insert(f.items[cat], at, pl)
	f.placesChanged(cat)
}

func sectionName(c FBCategory) string {
	switch c {
	case FBCatVolumes, FBCatSystem:
		return ""
	case FBCatBookmarks:
		return "[Bookmarks]"
	case FBCatRecent:
		return "[Recent]"
	}

	return ""
}

func sectionIcon(c FBCategory) icons.Icon {
	switch c {
	case FBCatVolumes, FBCatSystem:
		return icons.Icon{}
	case FBCatBookmarks:
		return icons.Bookmarks()
	case FBCatRecent:
		return icons.FileFolder()
	}

	return icons.Icon{}
}

func (f *Browser) fbBookmarkDir() {
	f.places.Add(FBCatBookmarks, f.dir, "", sectionIcon(FBCatBookmarks), false)
	f.SaveBookmarks()
}

func (f *Browser) reveal(i int) {
	if f.List != nil {
		f.List.Reveal(i)
	}
}

func isASCIIDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func digitRun(s string) (digits string, width int) {
	for width < len(s) && isASCIIDigit(s[width]) {
		width++
	}

	return strings.TrimLeft(s[:width], "0"), width
}
