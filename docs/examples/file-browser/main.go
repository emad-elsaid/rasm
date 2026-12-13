// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"log"
	"os"
	"path/filepath"
	"time"

	uiviews "github.com/emad-elsaid/bui-go/ui/views"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir, cleanup, err := makeSample()
	if err != nil {
		return err
	}
	defer cleanup()

	// #region file-browser
	browser := uiviews.FileBrowser(dir, uiviews.FileBrowserOpts{
		Mode:     kit.FBModeOpen,
		Multiple: true,
		Filters:  []string{"All Files\t*", "Images\t*.png *.jpg"},
	})
	// #endregion file-browser
	example.Show("file-browser", 760, 420, browser)
	return nil
}

// makeSample writes the demo files under a stable subdirectory name of a
// fresh temporary root. The returned cleanup removes only that root.
func makeSample() (dir string, cleanup func(), err error) {
	root, err := os.MkdirTemp("", "bui-docs-")
	if err != nil {
		return "", func() {}, err
	}
	dir = filepath.Join(root, "bui-docs-files")
	if err := writeSample(dir); err != nil {
		_ = os.RemoveAll(root)
		return "", func() {}, err
	}
	return dir, func() { _ = os.RemoveAll(root) }, nil
}

func writeSample(dir string) error {
	if err := os.MkdirAll(filepath.Join(dir, "Projects"), 0o755); err != nil {
		return err
	}
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.Local) // fixed mtime keeps the docs image stable
	for _, f := range []struct {
		name string
		size int
	}{
		{"scene.blend", 2_400_000},
		{"notes.txt", 1_240},
		{"render.png", 480_000},
	} {
		p := filepath.Join(dir, f.name)
		if err := os.WriteFile(p, make([]byte, f.size), 0o644); err != nil {
			return err
		}
		if err := os.Chtimes(p, now, now); err != nil {
			return err
		}
	}
	return nil
}
