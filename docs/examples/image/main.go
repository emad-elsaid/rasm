// SPDX-License-Identifier: GPL-3.0-or-later

// Command image compares contain and cover sizing for an embedded PNG.
package main

import (
	"embed"
	_ "image/png"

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
	image := image.New(
		"sample.png",
		image.Opt{Fill: true, FS: assets, Fit: "contain"},
	)
	// #endregion image
	example.Show("Image", 420, 300, image)
}

func alternate() {
	// #region image-alternate
	image := image.New(
		"sample.png",
		image.Opt{Fill: true, FS: assets, Fit: "cover"},
	)
	// #endregion image-alternate
	example.Show("Image alternate", 420, 300, image)
}
