// File list data and its view: entries, icons, sorting, filtering and the
// Name / Date Modified / Size columns. Port of upstream
// kit/intern/kit_filelist.c and kit_filelist_view.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filemodel

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/emad-elsaid/bui-go/core"
	"github.com/emad-elsaid/bui-go/kit"
)

// -- file types (ED_path_extension_type, ED_file_extension_icon) --------

var (
	gExtScript = []string{".py"}
	gExtText   = []string{
		".txt", ".glsl", ".osl", ".data", ".pov", ".ini", ".mcr", ".inc", ".fountain", ".toml",
		".md", ".json", ".c", ".h", ".cc", ".hh", ".cpp", ".rs", ".js", ".ts",
		".css", ".html", ".xml", ".yaml", ".yml", ".csv", ".log", ".cfg",
	}
)

var (
	gExtFont    = []string{".ttf", ".pfb", ".otf", ".woff", ".woff2"}
	gExtBtx     = []string{".btx"}
	gExtVolume  = []string{".vdb"}
	gExtArchive = []string{".zip", ".tar", ".gz", ".xz", ".bz2", ".7z", ".zst"}
	gExt3D      = []string{
		".abc", ".usd", ".usda", ".usdc", ".usdz", ".obj", ".mtl",
		".3ds", ".fbx", ".glb", ".gltf", ".svg", ".pdf", ".ply", ".stl",
	}
)

var gExtImage = []string{
	".png", ".tga", ".bmp", ".jpg", ".jpeg", ".sgi", ".rgb", ".rgba", ".tif", ".tiff", ".tx",
	".jp2", ".j2c", ".hdr", ".dds", ".dpx", ".cin", ".exr", ".psd", ".pdd", ".psb", ".webp",
	".avif", ".gif",
}

var gExtMovie = []string{
	".avi", ".flc", ".mov", ".movie", ".mp4", ".m4v", ".m2v", ".m2t", ".m2ts", ".mts",
	".ts", ".mv", ".avs", ".wmv", ".ogv", ".ogg", ".r3d", ".dv", ".mpeg", ".mpg",
	".mpg2", ".vob", ".mkv", ".flv", ".divx", ".xvid", ".mxf", ".webm",
}

var gExtAudio = []string{
	".wav", ".mp2", ".mp3", ".ac3", ".aac", ".flac", ".wma",
	".eac3", ".aif", ".aiff", ".m4a", ".mka", ".opus",
}

// gFileTypes is ED_path_extension_type's order: first match wins.
var gFileTypes = []struct {
	exts []string
	icon string
}{
	{gExtScript, "FILE_SCRIPT"},
	{gExtText, "FILE_TEXT"},
	{gExtFont, "FILE_FONT"},
	{gExtBtx, "FILE_BLANK"},
	{gExtVolume, "FILE_VOLUME"},
	{gExtArchive, "FILE_ARCHIVE"},
	{gExt3D, "FILE_3D"},
	{gExtImage, "FILE_IMAGE"},
	{gExtMovie, "FILE_MOVIE"},
	{gExtAudio, "FILE_SOUND"},
}

// asciiIEq is ascii_ieq.
func asciiIEq(a, b string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range len(a) {
		if fbFold(a[i]) != fbFold(b[i]) {
			return false
		}
	}

	return true
}

func extIn(dot string, exts []string) bool {
	for _, ext := range exts {
		if asciiIEq(dot, ext) {
			return true
		}
	}

	return false
}

// FileIconName is file_icon_name.
func FileIconName(name string) string {
	dot := strings.LastIndexByte(name, '.')
	if dot < 0 {
		return "FILE_BLANK"
	}
	suffix := name[dot:]
	if asciiIEq(suffix, ".blend") {
		return "FILE_BLEND"
	}
	if len(suffix) >= 7 && suffix[:6] == ".blend" && suffix[6] >= '0' && suffix[6] <= '9' {
		return "FILE_BACKUP" // file_is_blend_backup: ".blend1" ...
	}

	for _, t := range gFileTypes {
		if extIn(suffix, t.exts) {
			return t.icon
		}
	}

	return "FILE_BLANK"
}

// -- entries -----------------------------------------------------------

func fbSameDay(a, b time.Time) bool {
	al, bl := a.In(time.Local), b.In(time.Local)

	return al.Year() == bl.Year() && al.YearDay() == bl.YearDay()
}

// fbFormatDatetime is date_string::datetime with Today / Yesterday.
func fbFormatDatetime(f *Browser, t time.Time) string {
	lt := t.In(time.Local)
	hm := lt.Format("15:04")
	if fbSameDay(lt, f.Today) {
		return "Today " + hm
	}
	if fbSameDay(lt, f.Yesterday) {
		return "Yesterday " + hm
	}

	return lt.Format("02 Jan 2006 15:04")
}

// fbEntryAdd is fb_entry_add.
func fbEntryAdd(f *Browser, name string) *FBEntry {
	f.All = append(f.All, FBEntry{Name: name})

	return &f.All[len(f.All)-1]
}

// EntryDetails is filelist_geticon_file_type_ex + the details columns,
// cached the first time the row is drawn.
func EntryDetails(f *Browser, e *FBEntry) {
	kindIcons := [...]string{"", "FILE_FOLDER", "FILE_PARENT"}
	if e.HasDetails {
		return
	}
	icon := ""

	switch {
	case e.Kind == FBKindFile:
		icon = FileIconName(e.Name)
	case e.Kind == FBKindDir && e.Link:
		icon = "FOLDER_REDIRECT"
	default:
		icon = kindIcons[e.Kind]
	}
	e.Icon = kit.IconsLookup(icon)
	if e.Kind != FBKindParent {
		e.Date = fbFormatDatetime(f, e.Mtime)
	}
	if e.Kind == FBKindFile {
		e.SizeStr = core.StrFormatByteUnit(e.Size, true)
	}
	e.HasDetails = true
}

// EntriesFree is fb_entries_free.
func EntriesFree(f *Browser) {
	f.All = nil
	f.vis = nil
	f.Nvis = 0
}

// ReadDir is fb_read_dir.
func ReadDir(f *Browser) {
	EntriesFree(f)
	f.Err = ""
	now := time.Now()
	f.Today = now
	f.Yesterday = now.Add(-24 * time.Hour)
	if !fbOSPathIsRoot(f.Dir) {
		fbEntryAdd(f, "..").Kind = FBKindParent
	}
	if !fbOSReadDir(f) {
		f.Err = "Cannot open directory"
	}
}

// VisEntry is fb_vis_entry.
func VisEntry(f *Browser, i int) *FBEntry {
	if i >= 0 && i < f.Nvis {
		return &f.All[f.vis[i]]
	}

	return nil
}

// ShowHidden is fb_show_hidden.
func ShowHidden(f *Browser) bool {
	return f.BHidden != nil && f.BHidden.Value != 0
}

// FilterIndex is fb_filter_index.
func FilterIndex(f *Browser) int {
	if f.FilterDD != nil {
		return int(f.FilterDD.Value)
	}

	return 0
}

// CountSelected is fb_count_selected: files only, or any but "..".
func CountSelected(f *Browser, filesOnly bool) (count, last int) {
	last = -1

	for i := range f.Nvis {
		e := VisEntry(f, i)
		if !e.Sel || e.Kind == FBKindParent || (filesOnly && e.Kind != FBKindFile) {
			continue
		}
		count++
		last = i
	}

	return count, last
}

// SelectNone is fb_select_none.
func SelectNone(f *Browser) {
	for i := range f.All {
		f.All[i].Sel = false
	}
}

// -- sorting (filelist_sort.cc) ----------------------------------------

// fbCmpEntries is cmp_entries.
func fbCmpEntries(f *Browser, ia, ib int) int {
	a, b := &f.All[ia], &f.All[ib]
	if a.Kind != b.Kind { // "..", then folders, then files
		return cmp.Compare(b.Kind, a.Kind)
	}
	var r int

	switch {
	case f.Sort == FBSortTime && !a.Mtime.Equal(b.Mtime):
		r = b.Mtime.Compare(a.Mtime)
	case f.Sort == FBSortSize && a.Size != b.Size:
		r = cmp.Compare(b.Size, a.Size)
	default:
		r = core.StrcasecmpNatural(a.Name, b.Name) // compare_tiebreaker
	}
	if f.Invert {
		return -r
	}

	return r
}

// fbSortVisible uses Go's stable sort in place of sort_visible's merge sort.
func fbSortVisible(f *Browser) {
	slices.SortStableFunc(f.vis[:f.Nvis], func(a, b int) int {
		return fbCmpEntries(f, a, b)
	})
}

// -- filtering (filelist_filter.cc) ------------------------------------

func fbFold(c byte) int {
	if c >= 'A' && c <= 'Z' {
		return int(c) + 32
	}

	return int(c)
}

// fbSpecialMatch is special_match: a "[...]" class or "\x" escape, the
// item's length * 2 plus 1 when it matches.
func fbSpecialMatch(p string, c int) int {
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
	if c == int('[') {
		return 3
	}

	return 2
}

// GlobMatch is fnmatch() with FNM_CASEFOLD: '*', '?', "[...]" and "\x".
func GlobMatch(p, s string) bool {
	plain := !strings.ContainsAny(p, "[\\")
	star, retry := -1, 0

	pi, si := 0, 0
	for si < len(s) {
		cp, cs := 0, fbFold(s[si])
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

// fbMatchesFilter is matches_filter.
func fbMatchesFilter(f *Browser, e *FBEntry) bool {
	fi := FilterIndex(f)
	if e.Kind != FBKindFile || len(f.Filters) == 0 || fi < 0 || fi >= len(f.Filters) {
		return true
	}
	flt := &f.Filters[fi]

	matched := len(flt.Pats) == 0
	for i := 0; i < len(flt.Pats) && !matched; i++ {
		matched = GlobMatch(flt.Pats[i], e.Name)
	}

	return matched
}

// fbEntryVisible is entry_visible. pat is "*search*", or "" without one.
func fbEntryVisible(f *Browser, e *FBEntry, pat string) bool {
	return e.Kind == FBKindParent ||
		((!e.Hidden || ShowHidden(f)) && // is_hidden_dot_filename
			(f.Mode != kit.FBModeDirectory || e.Kind == FBKindDir) &&
			(pat == "" || GlobMatch(pat, e.Name)) && fbMatchesFilter(f, e))
}

// Fixed C buffers, emulated by truncation: FBData.Search, fb_filter_sort's
// pattern and fb_rename's name.
const (
	SearchMax = 255  // char search[256]
	GlobMax   = 299  // char pat[300]
	RenameMax = 1023 // char name[1024]
)

// fbTruncate mirrors writing s into an n-byte buffer with snprintf.
func fbTruncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}

	return s
}

// SearchPattern is fb_filter_sort's snprintf of "*search*" into char[300].
func SearchPattern(search string) string {
	return fbTruncate("*"+search+"*", GlobMax)
}

// RenameName is fb_rename's snprintf of name_in into char[1024].
func RenameName(name string) string {
	return fbTruncate(name, RenameMax)
}

// SearchSet is on_search: the field's text into the fixed search buffer.
func SearchSet(f *Browser, v string) {
	f.Search = fbTruncate(v, SearchMax)
	FilterSort(f)
}

// fbRowName is the name of the entry at visible row i, "" without one.
func fbRowName(f *Browser, i int) string {
	if i < 0 || i >= len(f.vis) || f.vis[i] >= len(f.All) {
		return ""
	}

	return f.All[f.vis[i]].Name
}

// fbRowOf is the visible row of the named entry, -1 when it is not shown.
func fbRowOf(f *Browser, name string) int {
	for k := range f.Nvis {
		if name != "" && VisEntry(f, k).Name == name {
			return k
		}
	}

	return -1
}

// FilterSort is fb_filter_sort.
func FilterSort(f *Browser) {
	fbFilterSortKeep(f, fbRowName(f, f.Active), fbRowName(f, f.Anchor))
}

// fbFilterSortKeep is fb_filter_sort; active and anchor follow their entries by name, else clear.
func fbFilterSortKeep(f *Browser, active, anchor string) {
	pat := ""
	if f.Search != "" {
		pat = SearchPattern(f.Search)
	}
	f.vis = make([]int, 0, len(f.All))

	f.Nvis = 0
	for i := range f.All {
		shown := fbEntryVisible(f, &f.All[i], pat)
		f.All[i].Sel = f.All[i].Sel && shown
		if shown {
			f.vis = append(f.vis, i)
		}
	}
	f.Nvis = len(f.vis)
	fbSortVisible(f)
	f.Active = fbRowOf(f, active)
	f.Anchor = fbRowOf(f, anchor)
	kit.Invalidate(f.List)
}

// ParseFilter is parse_filter: "Label\tpattern pattern ..."; a pattern
// starting with "." gets a "*".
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

// FiltersFree is fb_filters_free.
func FiltersFree(f *Browser) {
	f.Filters = nil
}

// FiltersSet is fb_filters_set.
func FiltersSet(f *Browser, v []string) {
	FiltersFree(f)
	f.Filters = make([]FBFilter, len(v))

	labels := make([]string, len(v))
	for i, s := range v {
		f.Filters[i] = ParseFilter(s)
		labels[i] = f.Filters[i].Label
	}
	if f.FilterDD != nil {
		f.FilterDD.SetItems(labels)
		f.FilterDD.Value = 0
	}
}

// fbSyncFilename is sync_filename: the name field follows the last
// selected file.
func fbSyncFilename(f *Browser) {
	e := VisEntry(f, f.Active)
	selectedFile := e != nil && e.Sel && e.Kind == FBKindFile
	if f.Fname != nil && selectedFile && f.Mode != kit.FBModeDirectory {
		f.Fname.Text = e.Name
		kit.Invalidate(f.Fname)
	}
	UpdateExec(f)
}

// ClickSelect is fb_click_select: click selects, Ctrl toggles (extend),
// Shift fills from the anchor.
func ClickSelect(f *Browser, i, mods int) {
	f.Confirm = ""
	e := VisEntry(f, i)
	if e == nil {
		return
	}
	multi := f.Multiple && e.Kind != FBKindParent

	switch {
	case multi && mods&kit.Shift != 0 && f.Anchor >= 0:
		if mods&kit.Ctrl == 0 {
			SelectNone(f)
		}

		fbSelectRange(f, i)
	case multi && mods&kit.Ctrl != 0:
		e.Sel = !e.Sel
		f.Anchor = i
	default:
		SelectNone(f)
		e.Sel = true
		f.Anchor = i
	}
	f.Active = i
	fbSyncFilename(f)
	kit.Invalidate(f.List)
}

// Walk is fb_walk: arrows move the active file; Shift extends.
func Walk(f *Browser, to, mods int) {
	if f.Nvis == 0 {
		return
	}
	to = kit.ClampI(to, 0, f.Nvis-1)
	extend := f.Multiple && mods&kit.Shift != 0
	if extend && f.Anchor < 0 {
		f.Anchor = max(f.Active, 0)
	}
	m := 0
	if extend {
		m = kit.Shift
	}
	ClickSelect(f, to, m) // Shift keeps the anchor
	f.reveal(to)
}

// fbRenameBegin is fb_rename_begin.
func fbRenameBegin(f *Browser, i int) {
	e := VisEntry(f, i)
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

func fbSelectRange(f *Browser, i int) {
	for k := min(f.Anchor, i); k <= max(f.Anchor, i); k++ {
		v := VisEntry(f, k)
		if v == nil {
			continue
		}
		v.Sel = v.Sel || v.Kind != FBKindParent
	}
}
