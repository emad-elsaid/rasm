// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"time"

	uiviews "github.com/emad-elsaid/bui-go/ui/views"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
)

func main() {
	dir := filepath.Join(os.TempDir(), "opencode", "bui-docs-files")
	_ = os.RemoveAll(dir)
	_ = os.MkdirAll(filepath.Join(dir, "Projects"), 0o755)
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.Local) // fixed mtime keeps the docs image stable
	for _, f := range []struct {
		name string
		size int
	}{
		{"scene.blend", 2_400_000},
		{"notes.txt", 1_240},
		{"render.png", 480_000},
	} {
		_ = os.WriteFile(filepath.Join(dir, f.name), make([]byte, f.size), 0o644)
		_ = os.Chtimes(filepath.Join(dir, f.name), now, now)
	}

	// #region file-browser
	browser := uiviews.FileBrowser("/tmp/opencode/bui-docs-files", uiviews.FileBrowserOpts{
		Mode:     kit.FBModeOpen,
		Multiple: true,
		Filters:  []string{"All Files\t*", "Images\t*.png *.jpg"},
	})
	// #endregion file-browser
	example.Show("file-browser", 760, 420, browser)
}
