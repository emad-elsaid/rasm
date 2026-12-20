// SPDX-License-Identifier: GPL-3.0-or-later

// Command video displays embedded and downloaded MP4 clips.
package main

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/internal/videoclip"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/video"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region video
	data, err := videoclip.Files.ReadFile("sample.mp4")
	if err != nil {
		panic(err)
	}
	view := video.New(bytes.NewReader(data), video.Opt{Fill: true, Loop: true})
	// #endregion video
	example.Show("Video playback", 640, 400, view)
}

// #region download
func download(url string) []byte {
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	const limit = 2 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit {
		return nil
	}

	return data
}

// #endregion download

func alternate() {
	// #region video-alternate
	const url = "https://interactive-examples.mdn.mozilla.net/media/cc0-videos/friday.mp4"
	data := download(url)
	if len(data) == 0 {
		example.Show("Remote video", 640, 400, label.New("Could not download the MDN clip.", label.Opt{}))

		return
	}
	view := video.New(bytes.NewReader(data), video.Opt{Fill: true, Loop: true})
	if view.Video().Err() != nil {
		example.Show("Remote video", 640, 400, label.New("Could not decode the MDN clip.", label.Opt{}))

		return
	}
	view.SetGeometry(kit.Geom{Reqh: 1})
	example.Show("Remote video", 640, 400, view)
	// #endregion video-alternate
}
