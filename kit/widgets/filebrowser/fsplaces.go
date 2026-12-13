// File browser system places, directory reading and bookmarks.txt
// (kit_filebrowser_posix.c, kit_fsmenu.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"bufio"
	"errors"
	"github.com/emad-elsaid/bui-go/kit"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/emad-elsaid/bui-go/core"
)

// fbOSReadDir is fb_os_read_dir: stat follows links, lstat tells them
// apart. The C read job is synchronous here; no worker thread.
func fbOSReadDir(f *fileBrowser) bool {
	d, err := os.Open(f.dir)
	if err != nil {
		return false
	}
	defer func() { _ = d.Close() }()
	names, err := d.Readdirnames(-1)
	if err != nil && err != io.EOF {
		f.err = "Error reading directory" // the listing keeps what was read
	}
	for _, name := range names {
		if name == "." || name == ".." {
			continue
		}
		full := fbPathJoin(f.dir, name)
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

// xdgUserDirs is fsmenu_xdg_user_dirs_parse: the KEY="value" lines of
// user-dirs.dirs, "$HOME/" expanded.
func xdgUserDirs(home string) map[string]string {
	cfg := home + "/.config/user-dirs.dirs"
	if xch := os.Getenv("XDG_CONFIG_HOME"); xch != "" {
		cfg = fbPathJoin(xch, "user-dirs.dirs")
	}
	fp, err := os.Open(cfg)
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

func readUserDirs(f *fileBrowser, home string) {
	xdg := xdgUserDirs(home)
	fbPlaceAdd(f, FBCatSystem, home, "Home", "HOME", false)
	for _, d := range fbUserDirsForOS() {
		p, ok := xdg[d.xdgKey]
		if !ok || d.xdgKey == "" {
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
			defer func() { _ = d.Close() }()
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
	if home := os.Getenv("HOME"); home != "" {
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

func fbPlaceDefaultLabel(path string) string {
	if fbOSPathIsRoot(path) {
		return path
	}
	return fbPathBasename(path)
}

func fbPlaceInsert(f *fileBrowser, cat FBCategory, at int, path, label, icon string) {
	pl := FBPlace{Path: path, Icon: kit.IconsLookup(icon), Label: label}
	if label == "" {
		pl.Label = fbPlaceDefaultLabel(path)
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
func fbReadBookmarks(f *fileBrowser) error {
	f.bookmarksBad = false
	f.places[FBCatBookmarks] = nil
	f.places[FBCatRecent] = nil
	if f.bookmarksPath == "" {
		return nil
	}
	fp, err := os.Open(f.bookmarksPath)
	if err != nil {
		return nil
	}
	defer func() { _ = fp.Close() }()
	sc := bufio.NewScanner(fp)
	sc.Buffer(make([]byte, 4096), 1<<20)
	cat := -1
	label := ""
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == fbSections[FBCatBookmarks]:
			cat = int(FBCatBookmarks)
		case line == fbSections[FBCatRecent]:
			cat = int(FBCatRecent)
		case strings.HasPrefix(line, "!#!"): // the label of the next path
			label = line[3:]
		case cat >= 0 && line != "":
			if fbPathIsDir(line) { // paths that are gone are skipped
				fbPlaceAdd(f, FBCategory(cat), line, label, fbSectionIcons[cat], false)
			}
			label = ""
		}
	}
	if err := sc.Err(); err != nil {
		f.bookmarksBad = true // a save would drop the unread rest
		f.err = "Could not read bookmarks"
		return err
	}
	return nil
}

// fbWriteBookmarks is fsmenu_write_file: a temp file renamed over the real one.
func fbWriteBookmarks(f *fileBrowser) error {
	if f.bookmarksPath == "" {
		return nil
	}
	if f.bookmarksBad {
		return errors.New("bookmarks file was not fully read")
	}
	if err := os.MkdirAll(filepath.Dir(f.bookmarksPath), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	for c := FBCatBookmarks; c <= FBCatRecent; c++ {
		b.WriteString(fbSections[c] + "\n")
		for _, p := range f.places[c] {
			if strings.ContainsAny(p.Path, "\r\n") {
				continue
			}
			if p.Label != fbPlaceDefaultLabel(p.Path) && !strings.ContainsAny(p.Label, "\r\n") {
				b.WriteString("!#!" + p.Label + "\n")
			}
			b.WriteString(p.Path + "\n")
		}
	}
	fp, err := os.CreateTemp(filepath.Dir(f.bookmarksPath), filepath.Base(f.bookmarksPath)+".tmp*")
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
		err = os.Rename(tmp, f.bookmarksPath)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}

// fbSaveBookmarks writes the file and reports a failure on the browser.
func fbSaveBookmarks(f *fileBrowser) {
	if fbWriteBookmarks(f) != nil {
		f.err = "Could not save bookmarks"
		fbInvalidate(f.list)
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
	fbSaveBookmarks(f)
	kit.Relayout(f.self)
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
	_ = fbReadBookmarks(f)
}

func fbInvalidate(n *kit.Node) {
	if n != nil {
		kit.Invalidate(n)
	}
}
