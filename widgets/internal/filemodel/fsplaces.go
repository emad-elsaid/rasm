// SPDX-License-Identifier: GPL-3.0-or-later

package filemodel

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/icons"
)

// fbOSReadDir reads entries synchronously, following links for metadata but retaining link identity.
func fbOSReadDir(f *Browser) bool {
	d, err := os.Open(f.Dir)
	if err != nil {
		return false
	}

	defer func() { _ = d.Close() }()

	names, err := d.Readdirnames(-1)
	if err != nil && err != io.EOF {
		f.Err = "Error reading directory" // the listing keeps what was read
	}

	for _, name := range names {
		if name == "." || name == ".." {
			continue
		}

		full := PathJoin(f.Dir, name)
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

		e.Mtime = time.Unix(0, 0) // Missing entries use the Unix epoch.
		if ok || lok {
			e.Size = use.Size()
			// Store modification times in whole seconds.
			e.Mtime = time.Unix(use.ModTime().Unix(), 0)
		}
	}

	return true
}

// fbUserDir is one of the six user folders, by its name in $HOME.
type fbUserDir struct {
	xdgKey, name string
	icon         icons.Icon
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

// XdgUserDirs reads user-dirs.dirs and expands $HOME/ in directory values.
func XdgUserDirs(home string) map[string]string {
	cfg := home + "/.config/user-dirs.dirs"
	if xch := os.Getenv("XDG_CONFIG_HOME"); xch != "" {
		cfg = PathJoin(xch, "user-dirs.dirs")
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

func readUserDirs(f *Browser, home string) {
	xdg := XdgUserDirs(home)
	PlaceAdd(f, FBCatSystem, home, "Home", icons.Home(), false)

	for _, d := range fbUserDirsForOS() {
		p, ok := xdg[d.xdgKey]
		if !ok || d.xdgKey == "" {
			p = PathJoin(home, d.name)
		}

		if PathIsDir(p) {
			PlaceAdd(f, FBCatSystem, p, d.name, d.icon, false)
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

// readVolumes lists device mounts excluding boot, EFI and snap loops, or /Volumes on macOS and / on other BSDs.
func readVolumes(f *Browser) bool {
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

			PlaceAdd(f, FBCatVolumes, dir, "", icons.DiskDrive(), true)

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

				PlaceAdd(f, FBCatVolumes, PathJoin("/Volumes", name), name, icons.DiskDrive(), true)

				found = true
			}
		}
	}

	return found
}

func fbOSReadSystem(f *Browser) {
	if home := os.Getenv("HOME"); home != "" {
		readUserDirs(f, home)
	}

	if !readVolumes(f) {
		PlaceAdd(f, FBCatVolumes, "/", "", icons.DiskDrive(), true)
	}
}

func fbPlaceFind(f *Browser, cat FBCategory, path string) int {
	return slices.IndexFunc(f.Places[cat], func(p FBPlace) bool { return p.Path == path })
}

func fbPlaceDefaultLabel(path string) string {
	if fbOSPathIsRoot(path) {
		return path
	}

	return PathBasename(path)
}

func fbPlaceInsert(f *Browser, cat FBCategory, at int, path, label string, icon icons.Icon) {
	pl := FBPlace{Path: path, Icon: icon, Label: label}
	if label == "" {
		pl.Label = fbPlaceDefaultLabel(path)
	}

	f.Places[cat] = slices.Insert(f.Places[cat], at, pl)
}

// PlaceRemove removes the indexed place from its category.
func PlaceRemove(f *Browser, cat FBCategory, i int) {
	if i < 0 || i >= len(f.Places[cat]) {
		return
	}

	f.Places[cat] = slices.Delete(f.Places[cat], i, i+1)
}

// PlaceAdd appends or inserts a place in sorted order, skipping duplicate paths.
func PlaceAdd(f *Browser, cat FBCategory, path, label string, icon icons.Icon, sorted bool) {
	p := PathSlashEnsure(path)
	if fbPlaceFind(f, cat, p) >= 0 {
		return
	}

	at := len(f.Places[cat])
	for sorted && at > 0 && core.StrcasecmpNatural(f.Places[cat][at-1].Path, p) > 0 {
		at--
	}

	fbPlaceInsert(f, cat, at, p, label, icon)
}

// shared: saved and newly added places use the same section labels and icons.
var (
	fbSections     = [FBCatNum]string{"", "", "[Bookmarks]", "[Recent]"}
	fbSectionIcons = [FBCatNum]icons.Icon{{}, {}, icons.Bookmarks(), icons.FileFolder()}
)

// ReadBookmarks loads saved places from the bookmarks file.
func ReadBookmarks(f *Browser) error {
	f.bookmarksBad = false
	f.Places[FBCatBookmarks] = nil
	f.Places[FBCatRecent] = nil

	if f.BookmarksPath == "" {
		return nil
	}

	fp, err := os.Open(f.BookmarksPath)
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
			if PathIsDir(line) { // paths that are gone are skipped
				PlaceAdd(f, FBCategory(cat), line, label, fbSectionIcons[cat], false)
			}

			label = ""
		}
	}

	if err := sc.Err(); err != nil {
		f.bookmarksBad = true // a save would drop the unread rest
		f.Err = "Could not read bookmarks"

		return err
	}

	return nil
}

// WriteBookmarks replaces the bookmarks file by renaming a temporary file.
func WriteBookmarks(f *Browser) error {
	if f.BookmarksPath == "" {
		return nil
	}

	if f.bookmarksBad {
		return errors.New("bookmarks file was not fully read")
	}

	if err := os.MkdirAll(filepath.Dir(f.BookmarksPath), 0o755); err != nil {
		return err
	}

	var b strings.Builder

	for c := FBCatBookmarks; c <= FBCatRecent; c++ {
		b.WriteString(fbSections[c] + "\n")

		for _, p := range f.Places[c] {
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
		err = os.Rename(tmp, f.BookmarksPath)
	}

	if err != nil {
		_ = os.Remove(tmp)
	}

	return err
}

// SaveBookmarks writes the file and reports a failure on the browser.
func SaveBookmarks(f *Browser) {
	if WriteBookmarks(f) != nil {
		f.Err = "Could not save bookmarks"
		rasm.Invalidate(f.List)
	}
}

// DefaultBookmarksPath uses $RASM_BOOKMARKS or the user's configuration directory.
func DefaultBookmarksPath() string {
	if env := os.Getenv("RASM_BOOKMARKS"); env != "" {
		return env
	}

	return OSBookmarksPath()
}

// AddRecent moves the directory to the front and trims the list to its limit.
func AddRecent(f *Browser, dir string) {
	if old := fbPlaceFind(f, FBCatRecent, dir); old >= 0 {
		PlaceRemove(f, FBCatRecent, old)
	}

	fbPlaceInsert(f, FBCatRecent, 0, dir, "", fbSectionIcons[FBCatRecent])

	for f.RecentLimit > 0 && len(f.Places[FBCatRecent]) > f.RecentLimit {
		PlaceRemove(f, FBCatRecent, len(f.Places[FBCatRecent])-1)
	}
}

func fbBookmarkDir(f *Browser) {
	PlaceAdd(f, FBCatBookmarks, f.Dir, "", fbSectionIcons[FBCatBookmarks], false)
	SaveBookmarks(f)
	rasm.Relayout(f.Self)
	rasm.Invalidate(f.Side)
}

// PlacesFree clears the browser's places.
func PlacesFree(f *Browser) {
	for c := range f.Places {
		f.Places[c] = nil
	}
}

// PlacesRead loads system locations and saved bookmarks.
func PlacesRead(f *Browser) {
	fbOSReadSystem(f)

	f.BookmarksPath = DefaultBookmarksPath()
	_ = ReadBookmarks(f)
}
