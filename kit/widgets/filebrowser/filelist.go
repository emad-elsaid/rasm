// File list data and its view: entries, icons, sorting, filtering and the
// Name / Date Modified / Size columns. Port of upstream
// kit/intern/kit_filelist.c and kit_filelist_view.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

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

// fbFileIconName is file_icon_name.
func fbFileIconName(name string) string {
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
func fbFormatDatetime(f *fileBrowser, t time.Time) string {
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

// fbEntryAdd is fb_entry_add.
func fbEntryAdd(f *fileBrowser, name string) *FBEntry {
	f.all = append(f.all, FBEntry{Name: name})

	return &f.all[len(f.all)-1]
}

// fbEntryDetails is filelist_geticon_file_type_ex + the details columns,
// cached the first time the row is drawn.
func fbEntryDetails(f *fileBrowser, e *FBEntry) {
	kindIcons := [...]string{"", "FILE_FOLDER", "FILE_PARENT"}
	if e.HasDetails {
		return
	}
	icon := ""

	switch {
	case e.Kind == FBKindFile:
		icon = fbFileIconName(e.Name)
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

// fbEntriesFree is fb_entries_free.
func fbEntriesFree(f *fileBrowser) {
	f.all = nil
	f.vis = nil
	f.nvis = 0
}

// fbReadDir is fb_read_dir.
func fbReadDir(f *fileBrowser) {
	fbEntriesFree(f)
	f.err = ""
	now := time.Now()
	f.today = now
	f.yesterday = now.Add(-24 * time.Hour)
	if !fbOSPathIsRoot(f.dir) {
		fbEntryAdd(f, "..").Kind = FBKindParent
	}
	if !fbOSReadDir(f) {
		f.err = "Cannot open directory"
	}
}

// fbVisEntry is fb_vis_entry.
func fbVisEntry(f *fileBrowser, i int) *FBEntry {
	if i >= 0 && i < f.nvis {
		return &f.all[f.vis[i]]
	}

	return nil
}

// fbShowHidden is fb_show_hidden.
func fbShowHidden(f *fileBrowser) bool {
	return f.bHidden != nil && f.bHidden.Value != 0
}

// fbFilterIndex is fb_filter_index.
func fbFilterIndex(f *fileBrowser) int {
	if f.filterDD != nil {
		return int(f.filterDD.Value)
	}

	return 0
}

// fbCountSelected is fb_count_selected: files only, or any but "..".
func fbCountSelected(f *fileBrowser, filesOnly bool) (count, last int) {
	last = -1

	for i := range f.nvis {
		e := fbVisEntry(f, i)
		if !e.Sel || e.Kind == FBKindParent || (filesOnly && e.Kind != FBKindFile) {
			continue
		}
		count++
		last = i
	}

	return count, last
}

// fbSelectNone is fb_select_none.
func fbSelectNone(f *fileBrowser) {
	for i := range f.all {
		f.all[i].Sel = false
	}
}

// -- sorting (filelist_sort.cc) ----------------------------------------

// fbCmpEntries is cmp_entries.
func fbCmpEntries(f *fileBrowser, ia, ib int) int {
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
		r = core.StrcasecmpNatural(a.Name, b.Name) // compare_tiebreaker
	}
	if f.invert {
		return -r
	}

	return r
}

// fbSortVisible uses Go's stable sort in place of sort_visible's merge sort.
func fbSortVisible(f *fileBrowser) {
	slices.SortStableFunc(f.vis[:f.nvis], func(a, b int) int {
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

// fbGlobMatch is fnmatch() with FNM_CASEFOLD: '*', '?', "[...]" and "\x".
func fbGlobMatch(p, s string) bool {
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
func fbMatchesFilter(f *fileBrowser, e *FBEntry) bool {
	fi := fbFilterIndex(f)
	if e.Kind != FBKindFile || len(f.filters) == 0 || fi < 0 || fi >= len(f.filters) {
		return true
	}
	flt := &f.filters[fi]

	matched := len(flt.Pats) == 0
	for i := 0; i < len(flt.Pats) && !matched; i++ {
		matched = fbGlobMatch(flt.Pats[i], e.Name)
	}

	return matched
}

// fbEntryVisible is entry_visible. pat is "*search*", or "" without one.
func fbEntryVisible(f *fileBrowser, e *FBEntry, pat string) bool {
	return e.Kind == FBKindParent ||
		((!e.Hidden || fbShowHidden(f)) && // is_hidden_dot_filename
			(f.mode != kit.FBModeDirectory || e.Kind == FBKindDir) &&
			(pat == "" || fbGlobMatch(pat, e.Name)) && fbMatchesFilter(f, e))
}

// Fixed C buffers, emulated by truncation: FBData.search, fb_filter_sort's
// pattern and fb_rename's name.
const (
	fbSearchMax = 255  // char search[256]
	fbGlobMax   = 299  // char pat[300]
	fbRenameMax = 1023 // char name[1024]
)

// fbTruncate mirrors writing s into an n-byte buffer with snprintf.
func fbTruncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}

	return s
}

// fbSearchPattern is fb_filter_sort's snprintf of "*search*" into char[300].
func fbSearchPattern(search string) string {
	return fbTruncate("*"+search+"*", fbGlobMax)
}

// fbRenameName is fb_rename's snprintf of name_in into char[1024].
func fbRenameName(name string) string {
	return fbTruncate(name, fbRenameMax)
}

// fbSearchSet is on_search: the field's text into the fixed search buffer.
func fbSearchSet(f *fileBrowser, v string) {
	f.search = fbTruncate(v, fbSearchMax)
	fbFilterSort(f)
}

// fbRowName is the name of the entry at visible row i, "" without one.
func fbRowName(f *fileBrowser, i int) string {
	if i < 0 || i >= len(f.vis) || f.vis[i] >= len(f.all) {
		return ""
	}

	return f.all[f.vis[i]].Name
}

// fbRowOf is the visible row of the named entry, -1 when it is not shown.
func fbRowOf(f *fileBrowser, name string) int {
	for k := range f.nvis {
		if name != "" && fbVisEntry(f, k).Name == name {
			return k
		}
	}

	return -1
}

// fbFilterSort is fb_filter_sort.
func fbFilterSort(f *fileBrowser) {
	fbFilterSortKeep(f, fbRowName(f, f.active), fbRowName(f, f.anchor))
}

// fbFilterSortKeep is fb_filter_sort; active and anchor follow their entries by name, else clear.
func fbFilterSortKeep(f *fileBrowser, active, anchor string) {
	pat := ""
	if f.search != "" {
		pat = fbSearchPattern(f.search)
	}
	f.vis = make([]int, 0, len(f.all))

	f.nvis = 0
	for i := range f.all {
		shown := fbEntryVisible(f, &f.all[i], pat)
		f.all[i].Sel = f.all[i].Sel && shown
		if shown {
			f.vis = append(f.vis, i)
		}
	}
	f.nvis = len(f.vis)
	fbSortVisible(f)
	f.active = fbRowOf(f, active)
	f.anchor = fbRowOf(f, anchor)
	fbInvalidate(f.list)
}

// fbParseFilter is parse_filter: "Label\tpattern pattern ..."; a pattern
// starting with "." gets a "*".
func fbParseFilter(s string) FBFilter {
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

// fbFiltersFree is fb_filters_free.
func fbFiltersFree(f *fileBrowser) {
	f.filters = nil
}

// fbFiltersSet is fb_filters_set.
func fbFiltersSet(f *fileBrowser, v []string) {
	fbFiltersFree(f)
	f.filters = make([]FBFilter, len(v))

	labels := make([]string, len(v))
	for i, s := range v {
		f.filters[i] = fbParseFilter(s)
		labels[i] = f.filters[i].Label
	}
	if f.filterDD != nil {
		f.filterDD.SetItems(labels)
		f.filterDD.Value = 0
	}
}

// -- list layout (ED_fileselect_init_layout) ---------------------------

const (
	fbColName = 0
	fbColDate = 1
	fbColSize = 2
	fbColNum  = 3
)

var fbColumns = [fbColNum]struct {
	name  string
	sort  FBSort
	align int
}{
	{"Name", FBSortAlpha, kit.AlignLeft},
	{"Date Modified", FBSortTime, kit.AlignLeft},
	{"Size", FBSortSize, kit.AlignRight},
}

type fbLayout struct {
	borderX, borderY, padTop, tileW, tileH, headerH, itemH, prvW, colPad int
	colW                                                                 [fbColNum]int
}

func fbListLayout(rd *kit.Renderer, n *kit.Node) fbLayout {
	var l fbLayout
	u := rd.Unit()
	l.borderX = int(0.4 * float32(u))
	l.borderY = int(0.05 * float32(u))
	l.padTop = 2 * l.borderY

	l.tileH = kit.IRound(kit.Ceil(rd.FontSize()*1.25) * 1.4) // fontstyle_height_max * 1.4
	l.tileW = n.W - 2*l.borderX
	l.headerH = int(float32(l.tileH)*1.2) + 2*l.borderY
	l.itemH = l.tileH + 2*l.borderY

	l.prvW = int(float32(u) * 0.8)   // ICON_DEFAULT_WIDTH_SCALE
	l.colPad = int(0.5 * float32(u)) // ATTRIBUTE_COLUMN_PADDING
	l.colW[fbColDate] = int(rd.TextWidth("30 Sep 2099 03:59", false) + 2*float32(l.colPad) + 0.5*float32(u))
	l.colW[fbColSize] = int(rd.TextWidth("098.7 MiB", false) + 2*float32(l.colPad))
	l.colW[fbColName] = l.tileW - l.colW[fbColDate] - l.colW[fbColSize]

	return l
}

func fbColumnX(n *kit.Node, l *fbLayout, c int) int {
	x := n.X
	for k := range c {
		x += l.colW[k]
	}

	return x
}

func fbColumnAt(n *kit.Node, l *fbLayout, x int) int {
	for c := range fbColNum {
		if x >= fbColumnX(n, l, c) && x < fbColumnX(n, l, c+1) {
			return c
		}
	}

	return -1
}

func fbContentH(n *kit.Node, l *fbLayout) int {
	return fileBrowserOf(n).nvis*l.itemH + 2*l.padTop
}

func fbViewH(n *kit.Node, l *fbLayout) int {
	return max(0, n.H-l.headerH)
}

func fbMaxScroll(n *kit.Node, l *fbLayout) int {
	return max(0, fbContentH(n, l)-fbViewH(n, l))
}

func fbViewRect(n *kit.Node, l *fbLayout) kit.Rect {
	return kit.R(n.X, n.Y+l.headerH, n.W, fbViewH(n, l))
}

// fbTileRect is tile_draw_rect_get (screen space, y down).
func fbTileRect(n *kit.Node, l *fbLayout, i int) kit.Rect {
	y := n.Y + l.headerH + l.padTop + l.borderY + i*l.itemH - n.Scroll

	return kit.R(n.X+l.borderX, y, l.tileW, l.tileH)
}

// FileListRowRect is tile_rect, exported for hosts and tests (Go addition).
func FileListRowRect(n *kit.Node, i int) kit.Rect {
	l := fbListLayout(kit.RendererOf(n), n)

	return fbTileRect(n, &l, i)
}

func fbRowAt(n *kit.Node, l *fbLayout, y int) int {
	rel := y - (n.Y + l.headerH + l.padTop) + n.Scroll
	i := -1
	if y >= n.Y+l.headerH && rel >= 0 {
		i = rel / l.itemH
	}
	if i < fileBrowserOf(n).nvis {
		return i
	}

	return -1
}

func fbHasScroller(n *kit.Node, l *fbLayout) bool {
	return fbContentH(n, l) > fbViewH(n, l)
}

func fbScrollerRects(n *kit.Node, l *fbLayout) (track, thumb kit.Rect) {
	wide := fileBrowserOf(n).scrollerHot || n.DragMode == 1
	area := fbViewRect(n, l)
	alpha := 0
	if wide {
		alpha = 255
	}

	return kit.ScrollerRects(area, n.Scroll, fbContentH(n, l), alpha)
}

// -- drawing -----------------------------------------------------------

// fbDrawName is file_draw_string with text_clip_middle_ex.
func fbDrawName(rd *kit.Renderer, rect kit.Rect, s string, col [4]uint8) {
	const ell = "…" // BLI_STR_UTF8_HORIZONTAL_ELLIPSIS
	length := len(s)

	buf := s
	for keep := length - 1; keep >= 0 && rd.TextWidth(buf, false) > float32(rect.W()); keep-- {
		l := keep / 2
		rs := length - (keep - keep/2)

		for l > 0 && (s[l]&0xC0) == 0x80 {
			l--
		}

		for rs < length && (s[rs]&0xC0) == 0x80 {
			rs++
		}
		buf = s[:l] + ell + s[rs:]
	}
	rd.TextInPad(rect, buf, col, kit.AlignLeft, false, 0)
}

// fbDrawTileBackground is draw_tile_background.
func fbDrawTileBackground(rd *kit.Renderer, r kit.Rect, selected, highlighted bool) {
	w := rd.Theme.ListItem
	bg, outline := w.Inner, w.Outline
	if selected {
		bg, outline = w.InnerSel, w.OutlineSel
	}
	bgF, outlineF := kit.RGBA(bg), kit.RGBA(outline)
	if highlighted { // hover: at least 10%
		bgF[3] = min(bgF[3]+0.1, 1.0)
	}
	rad := w.Roundness * float32(rd.Unit())
	if outlineF[3] > 0 {
		rd.RoundBox(float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H()), rad, kit.CnrAll, outlineF)
	}
	if bgF[3] > 0 {
		in := 0
		if outlineF[3] > 0 {
			in = 1
		}
		rd.RoundBox(float32(r.Xmin+in), float32(r.Ymin+in), float32(r.W()-2*in), float32(r.H()-2*in),
			max(0, rad-float32(in)), kit.CnrAll, bgF)
	}
}

// fbDrawBackground is draw_background: alternating rows.
func fbDrawBackground(rd *kit.Renderer, n *kit.Node, l *fbLayout, first, rows int) {
	alt := kit.ColorOver(rd.Theme.FileRowAlternate, rd.Theme.FileBack)
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.FileBack)

	for i := first | 1; i < first+rows; i += 2 {
		rd.Fill(float32(n.X), float32(fbTileRect(n, l, i).Ymin-l.borderY), float32(n.W),
			float32(l.itemH), alt)
	}
}

func fbDrawRow(rd *kit.Renderer, n *kit.Node, l *fbLayout, i int) {
	f := fileBrowserOf(n)
	e := fbVisEntry(f, i)
	t := fbTileRect(n, l, i)
	fbEntryDetails(f, e)
	editing := n.Edit != nil && i == n.Widget.(*Filelist).RenameRow
	padx := int(0.1 * float32(rd.Unit()))
	if !editing {
		fbDrawTileBackground(rd, t, e.Sel, n.Hovered() && i == n.Hot)
	}
	// file preview thumbnails are deferred with the image cache; the C list draws icons.
	alpha := float32(1)
	if e.Hidden {
		alpha = 0.5 // file_add_icon_but: hidden files at half alpha
	}
	rd.Icon(e.Icon, float32(t.Xmin+padx)+float32(l.prvW)*0.5,
		float32(t.Ymin)+float32(t.H())*0.5, nil, alpha, 0)
	tr := t // text_draw_rect_get
	tr.Xmin += l.prvW + 2*padx + 1
	tr.Xmax = t.Xmin + l.colW[fbColName] - l.borderX
	if editing {
		rd.TeDraw(n.Edit, &tr, rd.Theme.Textfield.Text)
	} else {
		col := rd.Theme.ListItem.Text
		if e.Sel {
			col = rd.Theme.ListItem.TextSel
		}
		fbDrawName(rd, tr, e.Name, col)
	}
	// draw_details_columns
	var details [fbColNum]string
	var shown [fbColNum]bool
	if e.Kind != FBKindParent {
		details[fbColDate], shown[fbColDate] = e.Date, true
	}
	if e.Kind == FBKindFile {
		details[fbColSize], shown[fbColSize] = e.SizeStr, true
	}

	for c := fbColDate; c < fbColNum; c++ {
		cr := kit.R(fbColumnX(n, l, c)+l.colPad, t.Ymin, l.colW[c]-2*l.colPad, t.H())
		if shown[c] {
			rd.TextInPad(cr, details[c], rd.Theme.FileText, fbColumns[c].align, false, 0)
		}
	}
}

// fbDrawHint is draw_hint: "No items" / filter / error, in the first free tile.
func fbDrawHint(rd *kit.Renderer, n *kit.Node, l *fbLayout) {
	f := fileBrowserOf(n)
	if msg := fbConfirmText(f); msg != "" {
		h := l.tileH
		rd.Fill(float32(n.X), float32(n.Y+n.H-h), float32(n.W), float32(h), kit.ColorShade(rd.Theme.FileBack, 11))
		rd.TextOut(float32(n.X+rd.Unit()), float32(n.Y+n.H-h)+0.7*float32(rd.Unit()), msg, rd.Theme.FileText, false)

		return
	}
	onlyParent := f.nvis == 1 && fbVisEntry(f, 0).Kind == FBKindParent
	if f.nvis > 0 && (!onlyParent || f.err == "") {
		return
	}
	t := fbTileRect(n, l, f.nvis)
	c := rd.Theme.FileText
	if f.search == "" {
		c[3] /= 2
	}
	msg := "No items"
	if f.err != "" {
		msg = f.err
	} else if f.search != "" {
		msg = "No results match the search filter"
	}
	rd.TextOut(float32(t.Xmin+rd.Unit()), float32(t.Ymin)+0.7*float32(rd.Unit()), msg, c, false)
}

// fbDrawColumnHeader is draw_fixed_header_background + the column header,
// drawn last.
func fbDrawColumnHeader(rd *kit.Renderer, n *kit.Node, l *fbLayout) {
	f := fileBrowserOf(n)
	back := kit.ColorShade(rd.Theme.FileBack, 11)
	div := kit.ColorShade(rd.Theme.FileBack, -10)
	divc, tc := kit.RGBA(div), kit.RGBA(rd.Theme.FileText)
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(l.headerH), back)

	dividerPad := 0.2 * float32(l.headerH)
	for c := range fbColNum {
		sx := fbColumnX(n, l, c)
		if f.sort == fbColumns[c].sort { // the active sort triangle, 't' when inverted
			dir := byte('v')
			if f.invert {
				dir = 't'
			}
			rd.Tria(float32(sx+l.colW[c])-0.3*float32(rd.Unit())-float32(l.colPad)/2.0,
				float32(n.Y)+float32(l.headerH)*0.5, dir, tc, 0)
		}
		hr := kit.R(sx+l.colPad, n.Y+l.borderY, l.colW[c]-2*l.colPad, l.headerH-l.borderY)
		rd.TextInPad(hr, fbColumns[c].name, rd.Theme.FileText, kit.AlignLeft, false, 0)
		if c != fbColName {
			rd.R.Line(float32(sx-1), float32(n.Y)+dividerPad, float32(sx-1),
				float32(n.Y+l.headerH)-dividerPad, 1, divc)
		}
	}
	rd.R.Line(float32(n.X), float32(n.Y)+0.5, float32(n.X+n.W), float32(n.Y)+0.5, 1, divc)
	rd.R.Line(float32(n.X), float32(n.Y+l.headerH)-0.5, float32(n.X+n.W),
		float32(n.Y+l.headerH)-0.5, 1, divc)
}

// Draw clamps scrolling and paints visible entries beneath a fixed header.
func (w *Filelist) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	l := fbListLayout(rd, n)
	n.Scroll = kit.ClampI(n.Scroll, 0, fbMaxScroll(n, &l))
	first := max(0, (n.Scroll-l.padTop)/l.itemH)
	rows := fbViewH(n, &l)/l.itemH + 2
	v := fbViewRect(n, &l)
	rd.ClipPush(v.Xmin, v.Ymin, v.W(), v.H()) // the header draws its own back
	fbDrawBackground(rd, n, &l, first, rows)

	for i := first; i < fileBrowserOf(n).nvis && i < first+rows; i++ {
		fbDrawRow(rd, n, &l, i)
	}
	fbDrawHint(rd, n, &l)
	rd.ClipPop()
	fbDrawColumnHeader(rd, n, &l)
	if fbHasScroller(n, &l) {
		track, thumb := fbScrollerRects(n, &l)
		alpha := 0
		if fileBrowserOf(n).scrollerHot || n.DragMode == 1 {
			alpha = 255
		}
		rd.ScrollerDraw(track, thumb, alpha, n.DragMode == 1)
	}
}

// -- selection (file_select, file_walk_select) -------------------------

// fbListSee is fb_list_see.
func fbListSee(n *kit.Node, i int) {
	if n == nil {
		return
	}
	l := fbListLayout(kit.RendererOf(n), n)
	y := l.padTop + i*l.itemH
	vh := fbViewH(n, &l)
	if y < n.Scroll {
		n.Scroll = y
	} else if y+l.itemH > n.Scroll+vh {
		n.Scroll = y + l.itemH - vh
	}
	n.Scroll = kit.ClampI(n.Scroll, 0, fbMaxScroll(n, &l))
	kit.Invalidate(n)
}

// fbSyncFilename is sync_filename: the name field follows the last
// selected file.
func fbSyncFilename(f *fileBrowser) {
	e := fbVisEntry(f, f.active)
	selectedFile := e != nil && e.Sel && e.Kind == FBKindFile
	if f.fname != nil && selectedFile && f.mode != kit.FBModeDirectory {
		f.fname.Text = e.Name
		fbInvalidate(f.fname)
	}
	fbUpdateExec(f)
}

// fbClickSelect is fb_click_select: click selects, Ctrl toggles (extend),
// Shift fills from the anchor.
func fbClickSelect(f *fileBrowser, i, mods int) {
	f.confirm = ""
	e := fbVisEntry(f, i)
	if e == nil {
		return
	}
	multi := f.multiple && e.Kind != FBKindParent

	switch {
	case multi && mods&kit.Shift != 0 && f.anchor >= 0:
		if mods&kit.Ctrl == 0 {
			fbSelectNone(f)
		}

		fbSelectRange(f, i)
	case multi && mods&kit.Ctrl != 0:
		e.Sel = !e.Sel
		f.anchor = i
	default:
		fbSelectNone(f)
		e.Sel = true
		f.anchor = i
	}
	f.active = i
	fbSyncFilename(f)
	fbInvalidate(f.list)
}

// fbWalk is fb_walk: arrows move the active file; Shift extends.
func fbWalk(f *fileBrowser, to, mods int) {
	if f.nvis == 0 {
		return
	}
	to = kit.ClampI(to, 0, f.nvis-1)
	extend := f.multiple && mods&kit.Shift != 0
	if extend && f.anchor < 0 {
		f.anchor = max(f.active, 0)
	}
	m := 0
	if extend {
		m = kit.Shift
	}
	fbClickSelect(f, to, m) // Shift keeps the anchor
	fbListSee(f.list, to)
}

// fbRenameBegin is fb_rename_begin.
func fbRenameBegin(f *fileBrowser, i int) {
	e := fbVisEntry(f, i)
	if e == nil || e.Kind == FBKindParent || f.list == nil {
		return
	}
	f.list.Widget.(*Filelist).RenameRow = i
	kit.BeginEdit(f.list, e.Name, true)
	fbListSee(f.list, i)
}

// -- list input --------------------------------------------------------

// fbEndRename is end_rename: file_params_rename_end.
func fbEndRename(n *kit.Node) {
	ctx := n.Ctx()
	if n.Edit != nil && ctx != nil && ctx.Focus == n {
		ctx.FocusNode(nil)
	}
}

// fbPressHeader is file_column_sort_ui_context.
func fbPressHeader(n *kit.Node, l *fbLayout, e *kit.InputEvent) int {
	f := fileBrowserOf(n)
	c := fbColumnAt(n, l, e.X)
	if c >= 0 {
		f.invert = f.sort == fbColumns[c].sort && !f.invert
		f.sort = fbColumns[c].sort
		fbFilterSort(f)
	}

	return 1
}

// Press ends renaming and handles selection, sorting or scrollbar input.
func (w *Filelist) Press(e *kit.InputEvent) int {
	n := &w.Base
	f := w.state
	l := fbListLayout(kit.RendererOf(n), n)
	fbEndRename(n)
	n.DragMode = 0
	if f.scrollerHot && fbHasScroller(n, &l) && e.Y >= n.Y+l.headerH {
		return w.pressScroller(&l, e)
	}
	if e.Y < n.Y+l.headerH {
		return fbPressHeader(n, &l, e)
	}
	i := fbRowAt(n, &l, e.Y)
	if i >= 0 {
		fbClickSelect(f, i, e.Mods)

		return 1
	}
	fbSelectNone(f) // empty space deselects
	f.active = -1
	fbUpdateExec(f)
	kit.Invalidate(n)

	return 1
}

// Dbl opens an entry or repeats a header press.
func (w *Filelist) Dbl(e *kit.InputEvent) int {
	n := w.BaseWidget()
	f := fileBrowserOf(n)
	l := fbListLayout(kit.RendererOf(n), n)
	i := fbRowAt(n, &l, e.Y)
	if e.Y < n.Y+l.headerH || n.DragMode == 1 || i < 0 {
		if e.Y < n.Y+l.headerH { // a header click toggles again
			return w.Press(e)
		}

		return 1
	}
	if !fbVisEntry(f, i).Sel {
		fbClickSelect(f, i, 0)
	}
	fbOpenEntry(f, i)

	return 1
}

// Drag updates the scroll offset during a scrollbar drag.
func (w *Filelist) Drag(e *kit.InputEvent) int {
	n := w.BaseWidget()
	l := fbListLayout(kit.RendererOf(n), n)
	vh := max(1, fbViewH(n, &l))
	if n.DragMode != 1 {
		return 0
	}
	n.Scroll = kit.ClampI(int(float64(w.dragOrig)+float64(e.Dy)*float64(fbContentH(n, &l))/float64(vh)), 0,
		fbMaxScroll(n, &l))
	kit.Invalidate(n)

	return 1
}

// Release ends scrollbar dragging and requests a redraw.
func (w *Filelist) Release(e *kit.InputEvent) int {
	n := w.BaseWidget()
	n.DragMode = 0
	kit.Invalidate(n)

	return 1
}

// fbScrollerEdge is the left edge of the strip the scroller can cover.
func fbScrollerEdge(n *kit.Node) int {
	rd := kit.RendererOf(n)

	return n.X + n.W - int(0.45*float32(rd.Unit())+2*rd.Px()) - int(0.3*float32(rd.Unit()))
}

func fbDirtyRow(n *kit.Node, l *fbLayout, i int) {
	ctx := n.Ctx()
	v := fbViewRect(n, l)
	y := fbTileRect(n, l, i).Ymin - l.borderY
	if ctx != nil && i >= 0 {
		ctx.DirtyRect(kit.Rect{Xmin: n.X, Ymin: max(y, v.Ymin), Xmax: n.X + n.W, Ymax: min(y+l.itemH, v.Ymax)})
	}
}

func fbDirtyScroller(n *kit.Node, l *fbLayout) {
	ctx := n.Ctx()
	v := fbViewRect(n, l)
	if ctx != nil {
		ctx.DirtyRect(kit.Rect{Xmin: fbScrollerEdge(n), Ymin: v.Ymin, Xmax: v.Xmax, Ymax: v.Ymax})
	}
}

// fbSetHover is set_hover: only the rows and scroller that change redraw.
func fbSetHover(n *kit.Node, l *fbLayout, hot int, onScroller bool) {
	f := fileBrowserOf(n)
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

func fbListMove(n *kit.Node, e *kit.InputEvent) int {
	l := fbListLayout(kit.RendererOf(n), n)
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
	n := w.BaseWidget()
	l := fbListLayout(kit.RendererOf(n), n)
	fbSetHover(n, &l, -1, false)

	return 0
}

// Wheel scrolls two rows per step and returns zero at a blocked edge.
func (w *Filelist) Wheel(e *kit.InputEvent) int {
	n := w.BaseWidget()
	l := fbListLayout(kit.RendererOf(n), n)
	ns := kit.ClampI(n.Scroll-e.Delta*l.itemH*fbWheelRows, 0, fbMaxScroll(n, &l))
	if ns == n.Scroll {
		return 0
	}
	n.Scroll = ns
	kit.Invalidate(n) // first, so the hover rows below merge into it
	fbListMove(n, e)

	return 1
}

// Key is list_key: keys go to the rename field while editing.
func (w *Filelist) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()
	if n.Edit != nil {
		return kit.EditKey(n, e)
	}

	return fbKeymap(fileBrowserOf(n), e)
}

// FinishEdit applies a confirmed nonempty rename and clears the edit row.
func (w *Filelist) FinishEdit(confirm bool) {
	n := w.BaseWidget()
	f := fileBrowserOf(n)
	i := w.RenameRow
	w.RenameRow = -1
	if confirm && n.Edit != nil && n.Edit.Text != "" {
		fbRename(f, i, n.Edit.Text)
	}
	kit.Invalidate(n)
}

// CursorAt requests a text cursor only during renaming.
func (w *Filelist) CursorAt(x, y int) int {
	n := w.BaseWidget()
	if n.Edit != nil {
		return kit.CursorText
	}

	return kit.CursorDefault
}

// Measure returns the pixel size of a 16 by 8 UI unit listing.
func (w *Filelist) Measure(rd *kit.Renderer) (int, int) {
	return 16 * rd.Unit(), 8 * rd.Unit()
}

// fbListPageRows is fb_list_page_rows.
func fbListPageRows(n *kit.Node) int {
	if n == nil {
		return 1
	}
	l := fbListLayout(kit.RendererOf(n), n)

	return fbViewH(n, &l) / max(1, l.itemH)
}

// View is the Tk-style yview in rows.
func (w *Filelist) View(axis int) (first, visible, total int) {
	n := w.BaseWidget()
	l := fbListLayout(kit.RendererOf(n), n)
	if axis == 0 {
		return n.Scroll / max(1, l.itemH), fbViewH(n, &l) / max(1, l.itemH),
			fileBrowserOf(n).nvis
	}

	return 0, 1, 1
}

// SetView scrolls axis zero to a row, clamped to the listing bounds.
func (w *Filelist) SetView(axis, first int) {
	n := w.BaseWidget()
	l := fbListLayout(kit.RendererOf(n), n)
	if axis == 0 {
		n.Scroll = kit.ClampI(first*l.itemH, 0, fbMaxScroll(n, &l))
		kit.Invalidate(n)
	}
}

// Filelist displays the filtered entries of its owning browser.
type Filelist struct {
	kit.Base
	state     *fileBrowser
	dragOrig  int
	RenameRow int
}

// GetNum reads the rename row index, or -1 when inactive.
func (w *Filelist) GetNum(key string) (float64, bool) {
	if key == "rename_row" {
		return float64(w.RenameRow), true
	}

	return 0, false
}

// PointerMove tracks row and scrollbar hover.
func (w *Filelist) PointerMove(e *kit.InputEvent) int {
	n := w.BaseWidget()

	return fbListMove(n, e)
}

// WidgetInfo identifies the interactive directory listing.
func (w *Filelist) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "filelist", Flags: kit.ClsInteractive}
}

func (w *Filelist) pressScroller(l *fbLayout, e *kit.InputEvent) int {
	n := &w.Base
	f := w.state
	f.scrollerHot = true
	track, thumb := fbScrollerRects(n, l)
	vh := max(1, fbViewH(n, l))
	if e.Y < thumb.Ymin || e.Y >= thumb.Ymax {
		t := float32(e.Y-track.Ymin) / float32(vh) * float32(fbContentH(n, l))
		n.Scroll = kit.ClampI(int(t-float32(vh)*0.5), 0, fbMaxScroll(n, l))
	}
	n.DragMode = 1
	w.dragOrig = n.Scroll
	kit.Invalidate(n)

	return 1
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

func fbSelectRange(f *fileBrowser, i int) {
	for k := min(f.anchor, i); k <= max(f.anchor, i); k++ {
		v := fbVisEntry(f, k)
		if v == nil {
			continue
		}
		v.Sel = v.Sel || v.Kind != FBKindParent
	}
}
