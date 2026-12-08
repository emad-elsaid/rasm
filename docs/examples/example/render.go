// Package example renders documentation examples to PNGs.
// SPDX-License-Identifier: GPL-3.0-or-later
package example

import (
	"image/png"
	"os"
	"path/filepath"
	"runtime"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

// Run opens app, or renders it when BUI_DOCS_RENDER is set.
func Run(app *ui.App, name string, w, h int) {
	defer app.Close()
	if os.Getenv("BUI_DOCS_RENDER") == "" {
		app.Run()
		return
	}
	Save(app, name, w, h)
}

// Save renders app at w x h and writes docs/public/examples/<name>.png.
func Save(app *ui.App, name string, w, h int) {
	kit.SetTheme("dark")
	kit.SetScale(1)
	kit.SetAnimations(false)

	r := app.RenderRaster(w, h, true)
	if r == nil {
		panic("example: no raster")
	}
	_, file, _, ok := runtime.Caller(1)
	if !ok {
		panic("example: no caller")
	}
	dir := filepath.Join(filepath.Dir(file), "..", "..", "public", "examples")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, r.Image()); err != nil {
		panic(err)
	}
}
