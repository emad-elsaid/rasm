// SPDX-License-Identifier: GPL-3.0-or-later

// Command zoomview inspects illustrations and browses an embedded asset shelf.
package main

import (
	"embed"
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/gpu/imbuf/svg"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/zoomview"
)

//go:embed *.svg
var assets embed.FS // shared: the example bundles its SVGs in one read-only filesystem.

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region zoomview
	scene := image.New("summit.svg", image.Opt{FS: assets})
	status := label.New("Alt: measure   Shift: box   Ctrl: lasso", label.Opt{})
	view := zoomview.New(scene, zoomview.Opt{
		Zoom: 4, Rulers: true,
		GuidesX: []float64{72}, GuidesY: []float64{45},
		OnMeasure: func(_, _ zoomview.Point, d float64) {
			status.SetText(fmt.Sprintf("Distance: %.2f px", d))
		},
		OnSelect: func(s zoomview.Selection) {
			status.SetText(fmt.Sprintf("Peak selected: %t", s.Contains(zoomview.Point{X: 72, Y: 14})))
		},
	})
	reset := button.New("Reset view", button.Opt{OnClick: func() { view.SetView(0, 0, 4) }})
	root := column.New(column.Opt{Items: []flex.Item{{}, {Grow: 1}}}, row.New(row.Opt{}, status, reset), view)
	// #endregion zoomview
	show(620, 410, root)
}

func alternate() {
	// #region zoomview-alternate
	preview := image.New("dunes.svg", image.Opt{FS: assets})
	view := zoomview.New(preview, zoomview.Opt{Zoom: 3, Rulers: true})

	shelf := grid.New(grid.Opt{Columns: new(1)})
	for _, name := range []string{"dunes.svg", "summit.svg", "harbor.svg"} {
		thumb := image.New(name, image.Opt{FS: assets, Events: true})
		open := func() {
			preview.SetSource(name)
			view.Clear()
			view.SetView(0, 0, 3)
		}

		rasm.On(thumb, rasm.Handlers{Press: func(rasm.Widget, int, int, int, int) { open() }})
		shelf.Add(column.New(column.Opt{}, thumb, button.New(name, button.Opt{OnClick: open})))
	}

	root := split.New(shelf, view, split.Opt{Factor: new(0.24)})
	// #endregion zoomview-alternate
	show(660, 376, root)
}

func show(w, h int, root rasm.Widget) {
	images := rasm.NewImageCache(svg.Decoder())
	defer images.Exit()

	window := app.New().NewWindowWith("zoomview", [2]int{w, h}, app.Opts{
		Padding: new(16), Spacing: new(10), Images: images,
	}, root)
	window.Root.SetItem(root, flex.Item{Grow: 1})
	example.Run(window)
}
