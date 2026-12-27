// SPDX-License-Identifier: GPL-3.0-or-later

// Command image compares contain and cover sizing for an embedded PNG.
package main

import (
	"embed"
	_ "image/png"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/image"
)

//go:embed sample.png
var assets embed.FS // shared: image variants load the same embedded sample.

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region image
	picture := rasm.Init(&image.Image{Source: "sample.png", FS: assets, ImageFit: rasm.FitContain})
	// #endregion image
	example.ShowFilled("Image", 420, 300, picture)
}

func alternate() {
	// #region image-alternate
	picture := rasm.Init(&image.Image{Source: "sample.png", FS: assets, ImageFit: rasm.FitCover})
	// #endregion image-alternate
	example.ShowFilled("Image alternate", 420, 300, picture)
}
