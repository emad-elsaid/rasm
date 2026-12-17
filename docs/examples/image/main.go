// SPDX-License-Identifier: GPL-3.0-or-later

// Command image compares contain and cover sizing for an embedded PNG.
package main

import (
	"embed"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uimmedia "github.com/emad-elsaid/bui-go/ui/media"
)

//go:embed sample.png
var assets embed.FS

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region image
	image := uimmedia.Image(
		"sample.png",
		uimmedia.ImageOpts{Fill: true, FS: assets, Fit: "contain"},
	)
	// #endregion image
	example.Show("Image", 420, 300, image)
}

func alternate() {
	// #region image-alternate
	image := uimmedia.Image(
		"sample.png",
		uimmedia.ImageOpts{Fill: true, FS: assets, Fit: "cover"},
	)
	// #endregion image-alternate
	example.Show("Image alternate", 420, 300, image)
}
