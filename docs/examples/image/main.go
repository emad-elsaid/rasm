// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uimmedia "github.com/emad-elsaid/bui-go/ui/media"
)

func main() {
	if example.Alternate() {
		alternate()
		return
	}
	// #region image
	image := uimmedia.Image(
		"docs/examples/image/sample.png",
		uimmedia.ImageOpts{Fit: "contain"},
	)
	// #endregion image
	example.Show("Image", 420, 300, image)
}

func alternate() {
	// #region image-alternate
	image := uimmedia.Image(
		"docs/examples/image/sample.png",
		uimmedia.ImageOpts{Fit: "cover"},
	)
	// #endregion image-alternate
	example.Show("Image alternate", 420, 300, image)
}
