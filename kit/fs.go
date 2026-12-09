// File browser platform layer: the BLI_path_utils subset, POSIX directory
// reading, system places and bookmarks.txt. Port of upstream
// kit/intern/kit_filebrowser_paths.c, kit_filebrowser_posix.c and
// kit/intern/kit_fsmenu.c. Windows drive prefixes are deferred.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/emad-elsaid/bui-go/core"
)

// -- paths (kit_filebrowser_paths.c) -----------------------------------

// fbOSSep is fb_os_sep: POSIX only; the Windows separator waits.
func fbOSSep() byte { return '/' }

// fbOSIsSep is fb_os_is_sep.
func fbOSIsSep(c byte) bool { return c == '/' }

// fbOSRootLen is fb_os_root_len: a drive prefix on Windows, 0 here.
func fbOSRootLen(string) int { return 0 }

// fbOSPathIsAbsolute is fb_os_path_is_absolute.
func fbOSPathIsAbsolute(p string) bool { return len(p) > 0 && p[0] == '/' }

// fbOSPathIsRoot is fb_os_path_is_root.
func fbOSPathIsRoot(p string) bool { return p == "/" }

// fbOSGetcwd is fb_os_getcwd.
func fbOSGetcwd() (string, bool) {
	dir, err := os.Getwd()
	return dir, err == nil
}

// fbOSMkdir is fb_os_mkdir: mkdir(p, 0777), one level.
func fbOSMkdir(p string) bool { return os.Mkdir(p, 0777) == nil }

// fbOSHome is fb_os_home.
func fbOSHome() string {
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	return ""
}

// fbOSBookmarksPath is fb_os_bookmarks_path.
func fbOSBookmarksPath() string {
	if xch := os.Getenv("XDG_CONFIG_HOME"); xch != "" {
		return fbPathJoin(fbPathJoin(xch, "bui"), "bookmarks.txt")
	}
	if home := fbOSHome(); home != "" {
		return home + "/.config/bui/bookmarks.txt"
	}
	return ""
}

// fbPathSlashEnsure is BLI_path_slash_ensure.
func fbPathSlashEnsure(p string) string {
	if p == "" || !fbOSIsSep(p[len(p)-1]) {
		return p + string(fbOSSep())
	}
	return p
}

// fbPathStripSlash is fb_path_strip_slash.
func fbPathStripSlash(p string) string {
	for len(p) > 1 && fbOSIsSep(p[len(p)-1]) && !fbOSPathIsRoot(p) {
		p = p[:len(p)-1]
	}
	return p
}

// fbPathParent is BLI_path_parent_dir: "/a/b/" -> "/a".
func fbPathParent(p string) (string, bool) {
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

// fbPathJoin is fb_path_join.
func fbPathJoin(dir, file string) string {
	if len(dir) > 0 && !fbOSIsSep(dir[len(dir)-1]) {
		return dir + string(fbOSSep()) + file
	}
	return dir + file
}

// fbPathIsDir is fb_path_is_dir.
func fbPathIsDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// fbPathExists is fb_path_exists.
func fbPathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// fbPathBasename is fb_path_basename: the last component, trailing
// separators ignored.
func fbPathBasename(p string) string {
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

// fbPathAbsolute is path_absolute: "~" and relative paths become absolute.
func fbPathAbsolute(p string) string {
	if len(p) > 0 && p[0] == '~' && (len(p) == 1 || fbOSIsSep(p[1])) {
		if home := fbOSHome(); home != "" {
			p = home + p[1:]
		}
	}
	if !fbOSPathIsAbsolute(p) {
		if cwd, ok := fbOSGetcwd(); ok {
			p = fbPathJoin(cwd, p)
		}
	}
	return p
}

// fbPathCollapse is path_collapse: separators, "." and ".." collapse; the
// root keeps its separator.
func fbPathCollapse(p string) string {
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
		} else if n > 0 && !(n == 1 && p[i] == '.') {
			out += string(fbOSSep()) + p[i:j]
		}
		i = j
	}
	if len(out) == root {
		out += string(fbOSSep())
	}
	return out
}

// fbPathNormalize is BLI_path_normalize, made absolute.
func fbPathNormalize(p string) string {
	return fbPathCollapse(fbPathAbsolute(p))
}

// fbPathResolve is fb_path_resolve: a typed name or path.
func fbPathResolve(dir, typed string) string {
	out := typed
	if !fbOSPathIsAbsolute(typed) && !(len(typed) > 0 && typed[0] == '~') {
		out = fbPathJoin(dir, typed)
	}
	return fbPathNormalize(out)
}

// -- POSIX directory reading (kit_filebrowser_posix.c) ------------------

// fbOSReadDir is fb_os_read_dir: stat follows links, lstat tells them
// apart. The C read job is synchronous here; no worker thread.
func fbOSReadDir(f *fileBrowser) bool {
	d, err := os.Open(f.dir)
	if err != nil {
		return false
	}
	defer d.Close()
	names, err := d.Readdirnames(-1)
	_ = err // C stops at the first readdir failure, keeping what it has
	for _, name := range names {
		if name == "." || name == ".." {
			continue
		}
		full := fbPathJoin(f.dir, name)
		st, stErr := os.Stat(full)
		lst, lstErr := os.Lstat(full)
		ok, lok := stErr == nil, lstErr == nil
		use := st
		if !ok {
			use = lst
		}
		e := fbEntryAdd(f, name)
		e.Hidden = name[0] == '.'
		e.Link = lok && lst.Mode()&os.ModeSymlink != 0
		if ok && st.IsDir() {
			e.Kind = FBKindDir
		} else {
			e.Kind = FBKindFile
		}
		e.Mtime = time.Unix(0, 0) // a vanished entry is time_t 0
		if ok || lok {
			e.Size = use.Size()
			// mtime is time_t: whole seconds, like the C.
			e.Mtime = time.Unix(use.ModTime().Unix(), 0)
		}
	}
	return true
}

// fbUserDir is one of the six user folders, by its name in $HOME.
type fbUserDir struct {
	xdgKey, name, icon string
}

var gUserDirs = []fbUserDir{
	{"XDG_DESKTOP_DIR", "Desktop", "DESKTOP"},
	{"XDG_DOCUMENTS_DIR", "Documents", "DOCUMENTS"},
	{"XDG_DOWNLOAD_DIR", "Downloads", "IMPORT"},
	{"XDG_VIDEOS_DIR", "Videos", "FILE_MOVIE"},
	{"XDG_PICTURES_DIR", "Pictures", "FILE_IMAGE"},
	{"XDG_MUSIC_DIR", "Music", "FILE_SOUND"},
}

// fbUserDirsForOS is the C's #ifdef __APPLE__ table difference.
func fbUserDirsForOS() []fbUserDir {
	if runtime.GOOS != "darwin" {
		return gUserDirs
	}
	dirs := append([]fbUserDir(nil), gUserDirs...)
	dirs[3] = fbUserDir{"", "Movies", "FILE_MOVIE"}
	return dirs
}

// xdgLookup is fsmenu_xdg_user_dirs_parse: the KEY="value" line of
// user-dirs.dirs, "$HOME/" expanded.
func xdgLookup(home, key string) (string, bool) {
	if key == "" {
		return "", false
	}
	cfg := ""
	if xch := os.Getenv("XDG_CONFIG_HOME"); xch != "" {
		cfg = fbPathJoin(xch, "user-dirs.dirs")
	} else {
		cfg = home + "/.config/user-dirs.dirs"
	}
	fp, err := os.Open(cfg)
	if err != nil {
		return "", false
	}
	defer fp.Close()
	sc := bufio.NewScanner(fp)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, key+"=") {
			continue
		}
		v := line[len(key)+1:]
		if len(v) < 2 || v[0] != '"' || v[len(v)-1] != '"' {
			continue
		}
		v = v[1 : len(v)-1]
		if strings.HasPrefix(v, "$HOME/") {
			return home + "/" + v[6:], true
		}
		return v, true
	}
	return "", false
}

func readUserDirs(f *fileBrowser, home string) {
	fbPlaceAdd(f, FBCatSystem, home, "Home", "HOME", false)
	for _, d := range fbUserDirsForOS() {
		p, ok := xdgLookup(home, d.xdgKey)
		if !ok {
			p = fbPathJoin(home, d.name)
		}
		if fbPathIsDir(p) {
			fbPlaceAdd(f, FBCatSystem, p, d.name, d.icon, false)
		}
	}
}

// dirPrefix is STRPREFIX, but only at a separator or the end.
func dirPrefix(a, b string) bool {
	return strings.HasPrefix(a, b) && (len(a) == len(b) || a[len(b)] == '/')
}

// mountUnescape decodes the octal escapes /proc/mounts uses.
func mountUnescape(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) &&
			s[i+1] >= '0' && s[i+1] <= '7' &&
			s[i+2] >= '0' && s[i+2] <= '7' &&
			s[i+3] >= '0' && s[i+3] <= '7' {
			b.WriteByte((s[i+1]-'0')<<6 | (s[i+2]-'0')<<3 | (s[i+3] - '0'))
			i += 3
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// readVolumes is read_volumes: /dev mount points without /boot, /efi and
// snap loop devices; macOS reads /Volumes. Other BSDs fall back to "/".
func readVolumes(f *fileBrowser) bool {
	found := false
	switch runtime.GOOS {
	case "linux":
		data, err := os.ReadFile("/proc/mounts")
		if err != nil {
			return false
		}
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			fsname, dir := fields[0], mountUnescape(fields[1])
			if dirPrefix(dir, "/boot") || dirPrefix(dir, "/efi") ||
				!dirPrefix(fsname, "/dev") || strings.HasPrefix(fsname, "/dev/loop") {
				continue
			}
			fbPlaceAdd(f, FBCatVolumes, dir, "", "DISK_DRIVE", true)
			found = true
		}
	case "darwin":
		d, err := os.Open("/Volumes")
		if err == nil {
			defer d.Close()
			names, _ := d.Readdirnames(-1)
			for _, name := range names {
				if name == "" || name[0] == '.' {
					continue
				}
				fbPlaceAdd(f, FBCatVolumes, fbPathJoin("/Volumes", name), name, "DISK_DRIVE", true)
				found = true
			}
		}
	}
	return found
}

// fbOSReadSystem is fb_os_read_system.
func fbOSReadSystem(f *fileBrowser) {
	if home := fbOSHome(); home != "" {
		readUserDirs(f, home)
	}
	if !readVolumes(f) {
		fbPlaceAdd(f, FBCatVolumes, "/", "", "DISK_DRIVE", true)
	}
}

// -- places (fsmenu_insert_entry / fsmenu_remove_entry) ----------------

func fbPlaceFind(f *fileBrowser, cat FBCategory, path string) int {
	for i, p := range f.places[cat] {
		if p.Path == path {
			return i
		}
	}
	return -1
}

func fbPlaceInsert(f *fileBrowser, cat FBCategory, at int, path, label, icon string) {
	pl := FBPlace{Path: path, Icon: IconsLookup(icon)}
	switch {
	case label != "":
		pl.Label = label
	case fbOSPathIsRoot(path):
		pl.Label = path
	default:
		pl.Label = fbPathBasename(path)
	}
	f.places[cat] = append(f.places[cat], FBPlace{})
	copy(f.places[cat][at+1:], f.places[cat][at:])
	f.places[cat][at] = pl
}

func fbPlaceRemove(f *fileBrowser, cat FBCategory, i int) {
	if i < 0 || i >= len(f.places[cat]) {
		return
	}
	copy(f.places[cat][i:], f.places[cat][i+1:])
	f.places[cat] = f.places[cat][:len(f.places[cat])-1]
}

// fbPlaceAdd is fb_place_add: FS_INSERT_LAST or FS_INSERT_SORTED; a path
// that is listed already is not added again.
func fbPlaceAdd(f *fileBrowser, cat FBCategory, path, label, icon string, sorted bool) {
	p := fbPathSlashEnsure(path)
	if fbPlaceFind(f, cat, p) >= 0 {
		return
	}
	at := len(f.places[cat])
	for sorted && at > 0 && core.StrcasecmpNatural(f.places[cat][at-1].Path, p) > 0 {
		at--
	}
	fbPlaceInsert(f, cat, at, p, label, icon)
}

// -- bookmarks.txt -----------------------------------------------------

var fbSections = [FBCatNum]string{"", "", "[Bookmarks]", "[Recent]"}
var fbSectionIcons = [FBCatNum]string{"", "", "BOOKMARKS", "FILE_FOLDER"}

// fbReadBookmarks is fsmenu_read_bookmarks.
func fbReadBookmarks(f *fileBrowser) {
	f.places[FBCatBookmarks] = nil
	f.places[FBCatRecent] = nil
	if f.bookmarksPath == "" {
		return
	}
	fp, err := os.Open(f.bookmarksPath)
	if err != nil {
		return
	}
	defer fp.Close()
	sc := bufio.NewScanner(fp)
	sc.Buffer(make([]byte, 4096), 1<<20)
	cat := -1
	for sc.Scan() {
		line := sc.Text()
		bookmarks := line == fbSections[FBCatBookmarks]
		recent := line == fbSections[FBCatRecent]
		if bookmarks {
			cat = int(FBCatBookmarks)
		} else if recent {
			cat = int(FBCatRecent)
		}
		// "!#!name" lines are labels; paths that are gone are skipped
		if !bookmarks && !recent && cat >= 0 && line != "" &&
			!strings.HasPrefix(line, "!#!") && fbPathIsDir(line) {
			fbPlaceAdd(f, FBCategory(cat), line, "", fbSectionIcons[cat], false)
		}
	}
}

// fbWriteBookmarks is fsmenu_write_file.
func fbWriteBookmarks(f *fileBrowser) {
	if f.bookmarksPath == "" {
		return
	}
	dir, ok := fbPathParent(f.bookmarksPath)
	if !ok {
		return
	}
	if !fbPathIsDir(dir) {
		fbOSMkdir(dir) // the config folder, one level
	}
	fp, err := os.Create(f.bookmarksPath)
	if err != nil {
		return
	}
	defer fp.Close()
	for c := FBCatBookmarks; c <= FBCatRecent; c++ {
		fmt.Fprintln(fp, fbSections[c])
		for _, p := range f.places[c] {
			fmt.Fprintln(fp, p.Path)
		}
	}
}

// fbDefaultBookmarksPath is default_bookmarks_path: $BUI_BOOKMARKS, else
// the config folder.
func fbDefaultBookmarksPath() string {
	if env := os.Getenv("BUI_BOOKMARKS"); env != "" {
		return env
	}
	return fbOSBookmarksPath()
}

// fbAddRecent is FS_INSERT_SAVE into Recent: first, once, at most
// U.recent_dirs entries.
func fbAddRecent(f *fileBrowser, dir string) {
	if old := fbPlaceFind(f, FBCatRecent, dir); old >= 0 {
		fbPlaceRemove(f, FBCatRecent, old)
	}
	fbPlaceInsert(f, FBCatRecent, 0, dir, "", fbSectionIcons[FBCatRecent])
	for len(f.places[FBCatRecent]) > fbRecentMax {
		fbPlaceRemove(f, FBCatRecent, len(f.places[FBCatRecent])-1)
	}
}

// fbBookmarkDir is file.bookmark_add.
func fbBookmarkDir(f *fileBrowser) {
	fbPlaceAdd(f, FBCatBookmarks, f.dir, "", fbSectionIcons[FBCatBookmarks], false)
	fbWriteBookmarks(f)
	relayout(f.self)
	fbInvalidate(f.side)
}

// fbPlacesFree is fb_places_free.
func fbPlacesFree(f *fileBrowser) {
	for c := range f.places {
		f.places[c] = nil
	}
}

// fbPlacesRead is fsmenu_read_system + fsmenu_read_bookmarks.
func fbPlacesRead(f *fileBrowser) {
	fbOSReadSystem(f)
	f.bookmarksPath = fbDefaultBookmarksPath()
	fbReadBookmarks(f)
}

func fbInvalidate(n *Node) {
	if n != nil {
		invalidate(n)
	}
}

// -- the tools-region place list (template_list over FILEBROWSER_UL_dir) --

type fbPlacesView struct {
	f   *fileBrowser
	cat FBCategory
}

func fbPlacesOf(n *Node) *fbPlacesView { return n.Ext.(*fbPlacesView) }

func fbPlacesPadPx() int { return int(fbPlacesPad * float32(Unit())) }

func (rd *Renderer) fbPlacesMeasure(n *Node) (int, int) {
	pv := fbPlacesOf(n)
	rows := maxi(1, len(pv.f.places[pv.cat]))
	return 6 * Unit(), rows*Unit() + 2*fbPlacesPadPx()
}

func fbPlacesRowAt(n *Node, y int) int {
	pv := fbPlacesOf(n)
	pad := fbPlacesPadPx()
	i := (y - n.Y - pad) / Unit()
	if y >= n.Y+pad && i < len(pv.f.places[pv.cat]) {
		return i
	}
	return -1
}

func (rd *Renderer) fbPlacesDraw(n *Node) {
	pv := fbPlacesOf(n)
	places := pv.f.places[pv.cat]
	r := n.nodeRect()
	box := rd.Theme.Box
	rd.WidgetBox(&box, r, CnrAll, nil)
	for i, pl := range places {
		row := R(n.X+fbPlacesPadPx(), n.Y+fbPlacesPadPx()+i*Unit(), n.W-2*fbPlacesPadPx(), Unit())
		active := pl.Path == pv.f.dir // the current folder
		st := 0
		if active {
			st |= STSelect
		}
		if i == n.Hot && n.Hovered() {
			st |= STHover
		}
		var w WCol
		WidgetState(&w, &rd.Theme.ListItem, st&STSelect)
		rd.WidgetListItemBut(&w, row, st)
		col := rd.Theme.ListItem.Text
		if active {
			col = rd.Theme.ListItem.TextSel
		}
		rd.TextIcon(row, pl.Label, pl.Icon, col, AlignLeft, true)
	}
}

func fbPlacesMove(n *Node, e *InputEvent) int {
	i := fbPlacesRowAt(n, e.Y)
	if i != n.Hot {
		n.Hot = i
		if i >= 0 {
			n.Desc = fbPlacesOf(n).f.places[fbPlacesOf(n).cat][i].Path // tooltip
		} else {
			n.Desc = ""
		}
		invalidate(n)
	}
	return 0
}

func fbPlacesLeave(n *Node) int {
	n.Hot = -1
	invalidate(n)
	return 0
}

func fbPlacesPress(n *Node, e *InputEvent) int {
	pv := fbPlacesOf(n)
	i := fbPlacesRowAt(n, e.Y)
	if i >= 0 {
		fbNavigate(pv.f, pv.f.places[pv.cat][i].Path, true)
	}
	return 1
}

// fbPlacesKey is file.bookmark_delete / file.reset_recent on the hovered
// row: Delete or X.
func fbPlacesKey(n *Node, e *InputEvent) int {
	pv := fbPlacesOf(n)
	removable := pv.cat == FBCatBookmarks || pv.cat == FBCatRecent
	if !removable || n.Hot < 0 ||
		!(keysymIs(e.Keysym, "Delete") || keysymIs(e.Keysym, "x")) {
		return 0 // bubbles up to the browser's keymap
	}
	fbPlaceRemove(pv.f, pv.cat, n.Hot)
	n.Hot = -1
	fbWriteBookmarks(pv.f)
	relayout(n)
	invalidate(n)
	return 1
}

// fbPlacesBehaviour is the tools-region place list class.
type fbPlacesBehaviour struct{}

func (fbPlacesBehaviour) ClassName() string { return "fsmenu" }
func (fbPlacesBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.fbPlacesMeasure(n)
}
func (fbPlacesBehaviour) Draw(rd *Renderer, n *Node)       { rd.fbPlacesDraw(n) }
func (fbPlacesBehaviour) Press(n *Node, e *InputEvent) int { return fbPlacesPress(n, e) }
func (fbPlacesBehaviour) Move(n *Node, e *InputEvent) int  { return fbPlacesMove(n, e) }
func (fbPlacesBehaviour) Leave(n *Node) int                { return fbPlacesLeave(n) }
func (fbPlacesBehaviour) Key(n *Node, e *InputEvent) int   { return fbPlacesKey(n, e) }

var fbPlacesClass = NewClass(fbPlacesBehaviour{}, ClassMeta{Name: "fsmenu", Flags: ClsInteractive})

// fbPlacesViewNew creates one list per category, in the panels' bodies.
func fbPlacesViewNew(f *fileBrowser, cat FBCategory, parent *Node) *Node {
	n := NewNodeOfClass(fbPlacesClass)
	n.Ext = &fbPlacesView{f: f, cat: cat}
	n.Hot = -1
	parent.Add(n)
	return n
}
