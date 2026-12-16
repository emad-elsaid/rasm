// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uimmedia "github.com/emad-elsaid/bui-go/ui/media"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()
		return
	}
	// #region video
	video := uimmedia.Video(
		"docs/examples/video/sample.mp4",
		uimmedia.VideoOpts{
			Autoplay: new(false),
			Controls: true,
			Muted:    true,
			Poster:   "docs/examples/video/poster.png",
			Fit:      "contain",
			OnState: func(state int) {
				fmt.Println("video state", state)
			},
		},
	)
	uimmedia.VideoPlay(video)
	status := uiwidgets.Label(
		fmt.Sprintf("Player state: %d", uimmedia.VideoState(video)),
		uiwidgets.LabelOpts{},
	)
	view := ui.Column(video, status)
	// #endregion video
	example.Show("Video API (native)", 640, 400, view)
}

func alternate() {
	// #region video-alternate
	video := uimmedia.Video(
		"docs/examples/video/sample.mp4",
		uimmedia.VideoOpts{
			Autoplay: new(false),
			Controls: false,
			Muted:    true,
			Poster:   "docs/examples/video/poster.png",
			Fit:      "cover",
			OnState: func(state int) {
				fmt.Println("alternate video state", state)
			},
		},
	)
	status := uiwidgets.Label(
		fmt.Sprintf("Player state: %d", uimmedia.VideoState(video)),
		uiwidgets.LabelOpts{},
	)
	view := ui.Column(video, status)
	// #endregion video-alternate
	example.Show("Video alternate API (native)", 640, 400, view)
}
