// Package example renders documentation examples to PNGs.
// SPDX-License-Identifier: GPL-3.0-or-later
package example

import (
	"image/png"
	"os"
	"path/filepath"
	"runtime"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/ui"
)

// Run opens app, or renders it when BUI_DOCS_RENDER is set.
func Run(app *ui.App, name string, w, h int) {
	defer app.Close()
	_ = host.SetRenderer("software") // docs keep the deterministic ImageData path
	if os.Getenv("BUI_DOCS_RENDER") == "" {
		_ = app.Run() // the example has no error UI
		return
	}
	Save(app, name, w, h)
}

// Show wraps children in a padded app, then runs or renders it.
func Show(name string, w, h int, children ...*kit.Node) {
	app := ui.NewApp(name, [2]int{w, h}, ui.AppOpts{
		Padding: ui.Ptr(16),
		Spacing: ui.Ptr(10),
	}, children...)
	Run(app, name, w, h)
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
	SaveRaster(r, name)
}

// SaveRaster writes an already-rendered frame.
func SaveRaster(r *gpu.Raster, name string) {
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
