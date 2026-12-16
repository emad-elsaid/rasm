// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"embed"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	uimmedia "github.com/emad-elsaid/bui-go/ui/media"
)

//go:embed sample.png
var assets embed.FS

func main() {
	kit.SetImageReader(assets.ReadFile)
	if example.Alternate() {
		alternate()
		return
	}
	// #region image
	image := uimmedia.Image(
		"sample.png",
		uimmedia.ImageOpts{Opts: ui.Opts{Fill: true}, Fit: "contain"},
	)
	// #endregion image
	example.Show("Image", 420, 300, image)
}

func alternate() {
	// #region image-alternate
	image := uimmedia.Image(
		"sample.png",
		uimmedia.ImageOpts{Opts: ui.Opts{Fill: true}, Fit: "cover"},
	)
	// #endregion image-alternate
	example.Show("Image alternate", 420, 300, image)
}
