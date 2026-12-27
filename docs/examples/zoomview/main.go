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
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/text"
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
	scene := rasm.Init(&image.Image{Source: "summit.svg", FS: assets, ImageFit: rasm.FitContain})
	status := rasm.Init(&text.Text{Text: "Alt: measure   Shift: box   Ctrl: lasso"})
	view := rasm.Init(&zoomview.ZoomView{
		Content: scene,
		Scale:   4,
		Rulers:  true,
		GuidesX: []float64{72},
		GuidesY: []float64{45},
		OnMeasure: func(_, _ zoomview.Point, d float64) {
			status.SetText(fmt.Sprintf("Distance: %.2f px", d))
		},
		OnSelect: func(s zoomview.Selection) {
			status.SetText(fmt.Sprintf("Peak selected: %t", s.Contains(zoomview.Point{X: 72, Y: 14})))
		},
	})
	reset := rasm.Init(&button.Button{Caption: text.Text{Text: "Reset view"}, OnClick: func() { view.SetView(0, 0, 4) }})
	root := rasm.Init(&column.Column{
		Items:   []flex.Item{{}, {Grow: 1}},
		Content: []rasm.Widget{rasm.Init(&row.Row{Content: []rasm.Widget{status, reset}}), view},
	})
	// #endregion zoomview
	show(620, 410, root)
}

func alternate() {
	// #region zoomview-alternate
	preview := rasm.Init(&image.Image{Source: "dunes.svg", FS: assets})
	view := rasm.Init(&zoomview.ZoomView{Content: preview, Scale: 3, Rulers: true})

	shelf := rasm.Init(&grid.Grid{Columns: 1})
	for _, name := range []string{"dunes.svg", "summit.svg", "harbor.svg"} {
		thumb := rasm.Init(&image.Image{Source: name, FS: assets, Events: true})
		open := func() {
			preview.SetSource(name)
			view.Clear()
			view.SetView(0, 0, 3)
		}

		rasm.On(thumb, rasm.Handlers{Press: func(rasm.Widget, int, int, int, int) { open() }})
		shelf.Add(rasm.Init(&column.Column{Content: []rasm.Widget{thumb, rasm.Init(&button.Button{Caption: text.Text{Text: name}, OnClick: open})}}))
	}

	root := rasm.Init(&split.Split{Left: shelf, Right: view, InitialRatio: 0.24})
	// #endregion zoomview-alternate
	show(660, 376, root)
}

func show(w, h int, root rasm.Widget) {
	images := rasm.NewImageCache(svg.Decoder())
	defer images.Exit()

	content := rasm.Init(&column.Column{Padding: 16, Items: []flex.Item{{Grow: 1}}, Content: []rasm.Widget{root}})
	window := app.New().NewWindowWith("zoomview", [2]int{w, h}, app.Opts{Images: images}, content)
	example.Run(window)
}
