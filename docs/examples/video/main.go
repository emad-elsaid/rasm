// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"embed"
	"fmt"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	uimmedia "github.com/emad-elsaid/bui-go/ui/media"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

//go:embed poster.png
var assets embed.FS

func main() {
	kit.SetImageReader(assets.ReadFile)
	if example.Alternate() {
		alternate()
		return
	}
	// #region video
	video := uimmedia.Video(
		"sample.mp4",
		uimmedia.VideoOpts{
			Opts:     ui.Opts{Fill: true},
			Autoplay: new(false),
			Controls: true,
			Muted:    true,
			Poster:   "poster.png",
			Fit:      "contain",
			OnState: func(state int) {
				fmt.Println("video state", state)
			},
		},
	)
	uimmedia.VideoPlay(video)
	status := uiwidgets.Label(
		fmt.Sprintf("Player state: %d (no video decoder)", uimmedia.VideoState(video)),
		uiwidgets.LabelOpts{},
	)
	// #endregion video
	example.Show("Video poster", 640, 400, video, status)
}

func alternate() {
	// #region video-alternate
	video := uimmedia.Video(
		"sample.mp4",
		uimmedia.VideoOpts{
			Opts:     ui.Opts{Fill: true},
			Autoplay: new(false),
			Controls: false,
			Muted:    true,
			Poster:   "poster.png",
			Fit:      "cover",
			OnState: func(state int) {
				fmt.Println("alternate video state", state)
			},
		},
	)
	status := uiwidgets.Label(
		fmt.Sprintf("Player state: %d (no video decoder)", uimmedia.VideoState(video)),
		uiwidgets.LabelOpts{},
	)
	// #endregion video-alternate
	example.Show("Video alternate poster", 640, 400, video, status)
}
