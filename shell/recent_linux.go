//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"errors"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/beevik/etree"
	"golang.org/x/sys/unix"
)

// shared: serialize read-modify-write of the user's single XBEL file.
var recentMu sync.Mutex

func recentPath() string {
	dir := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}

		dir = filepath.Join(home, ".local", "share")
	}

	return filepath.Join(dir, "recently-used.xbel")
}

func addRecentFile(appID, path string) bool {
	name := recentPath()
	abs, err := filepath.Abs(path)

	if err != nil || name == "" {
		return false
	}

	recentMu.Lock()
	defer recentMu.Unlock()

	if os.MkdirAll(filepath.Dir(name), 0o700) != nil {
		return false
	}

	lock, err := os.OpenFile(name+".lock", os.O_CREATE|os.O_RDWR|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return false
	}

	defer func() { _ = lock.Close() }()

	if unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB) != nil {
		return false
	}

	before, err := os.Lstat(name)
	if err != nil && !errors.Is(err, os.ErrNotExist) || before != nil && !before.Mode().IsRegular() {
		return false
	}

	doc := etree.NewDocument()

	err = doc.ReadFromFile(name)

	if errors.Is(err, os.ErrNotExist) {
		doc.CreateElement("xbel").CreateAttr("version", "1.0")
	} else if err != nil || doc.Root() == nil || doc.Root().Tag != "xbel" {
		return false
	}

	recordBookmark(doc.Root(), abs, appName(appID))

	return saveRecent(doc, name, before)
}

func recordBookmark(root *etree.Element, path, name string) {
	const ns = "http://www.freedesktop.org/standards/"

	root.CreateAttr("xmlns:bookmark", ns+"desktop-bookmarks")
	root.CreateAttr("xmlns:mime", ns+"shared-mime-info")

	now := time.Now().UTC().Format(time.RFC3339Nano)
	uri := (&url.URL{Scheme: "file", Path: path}).String()
	entry := findChild(root, "bookmark", "href", uri)

	if entry.SelectAttr("added") == nil {
		entry.CreateAttr("added", now)
	}

	entry.CreateAttr("modified", now)
	entry.CreateAttr("visited", now)

	meta := findChild(child(entry, "info"), "metadata", "owner", "http://freedesktop.org")
	kind, _, _ := mime.ParseMediaType(mime.TypeByExtension(filepath.Ext(path)))

	if kind == "" {
		kind = "application/octet-stream"
	}

	child(meta, "mime:mime-type").CreateAttr("type", kind)

	app := findChild(child(meta, "bookmark:applications"), "bookmark:application", "name", name)
	count, _ := strconv.Atoi(app.SelectAttrValue("count", "0"))
	app.CreateAttr("count", strconv.Itoa(count+1))
	app.CreateAttr("modified", now)
	app.CreateAttr("exec", "'xdg-open %u'")
}

func child(parent *etree.Element, tag string) *etree.Element {
	if el := parent.SelectElement(tag); el != nil {
		return el
	}

	return parent.CreateElement(tag)
}

func findChild(parent *etree.Element, tag, key, value string) *etree.Element {
	for _, el := range parent.SelectElements(tag) {
		if el.SelectAttrValue(key, "") == value {
			return el
		}
	}

	el := parent.CreateElement(tag)
	el.CreateAttr(key, value)

	return el
}

func saveRecent(doc *etree.Document, name string, before os.FileInfo) bool {
	f, err := os.CreateTemp(filepath.Dir(name), ".recent-*")
	if err != nil {
		return false
	}

	_, err = doc.WriteTo(f)
	if f.Close() != nil || err != nil || !unchanged(name, before) || os.Rename(f.Name(), name) != nil {
		_ = os.Remove(f.Name())

		return false
	}

	return true
}

func unchanged(name string, before os.FileInfo) bool {
	current, err := os.Lstat(name)
	if before == nil {
		return errors.Is(err, os.ErrNotExist)
	}

	return err == nil && os.SameFile(current, before) && current.ModTime().Equal(before.ModTime())
}
