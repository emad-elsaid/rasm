// SPDX-License-Identifier: GPL-3.0-or-later

// Command file-browser filters files in open and save dialogs.
package main

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/fsmenu"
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

	if example.Alternate() {
		alternate(dir)

		return nil
	}

	// #region file-browser
	browser := rasm.Init(&filebrowser.Filebrowser{
		Directory:   dir,
		InitialMode: filebrowser.FBModeOpen,
		MultiSelect: true,
		Filters:     []string{"All Files\t*", "Images\t*.png *.jpg"},
	})
	volumes := rasm.Init(&fsmenu.Fsmenu{})
	volumes.BindBrowser(browser.List().Browser(), filelist.FBCatVolumes)
	// #endregion file-browser
	example.Show("file-browser", 760, 460, volumes, browser)

	return nil
}

func alternate(dir string) {
	// #region file-browser-alternate
	browser := rasm.Init(&filebrowser.Filebrowser{
		Directory:   dir,
		InitialMode: filebrowser.FBModeSave,
		Filename:    "copy.blend",
		Button:      "Save As",
		Filters:     []string{"Scenes\t*.blend"},
	})
	// #endregion file-browser-alternate
	example.Show("file-browser-alternate", 760, 420, browser)
}

// makeSample writes demo files under a stable subdirectory name.
// The returned cleanup removes only the fresh temporary root.
func makeSample() (dir string, cleanup func(), err error) {
	root, err := os.MkdirTemp("", "rasm-docs-")
	if err != nil {
		return "", func() {}, err
	}

	dir = filepath.Join(root, "rasm-docs-files")
	if err := writeSample(dir); err != nil {
		_ = os.RemoveAll(root)

		return "", func() {}, err
	}

	return dir, func() { _ = os.RemoveAll(root) }, nil
}

func writeSample(dir string) error {
	projects := filepath.Join(dir, "Projects")
	if err := os.MkdirAll(projects, 0o750); err != nil {
		return err
	}

	// A fixed mtime keeps the docs image stable.
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.Local)

	for _, f := range []struct {
		name string
		size int
	}{
		{"scene.blend", 2_400_000},
		{"notes.txt", 1_240},
		{"render.png", 480_000},
	} {
		p := filepath.Join(dir, f.name)
		if err := os.WriteFile(p, make([]byte, f.size), 0o600); err != nil {
			return err
		}

		if err := os.Chtimes(p, now, now); err != nil {
			return err
		}
	}

	return nil
}
