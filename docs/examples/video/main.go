// SPDX-License-Identifier: GPL-3.0-or-later

// Command video plays an embedded video with keyboard and timeline controls.
package main

import (
	_ "embed"
	"io"
	"io/fs"
	"net/http"
	"testing/fstest"
	"time"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/internal/videoclip"
	"github.com/emad-elsaid/bui-go/ui/media"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

//go:embed poster.png
var poster []byte

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region video
	video := media.Video(
		"sample.mp4",
		media.VideoOpts{
			FS:       videoclip.Files,
			Fill:     true,
			Loop:     true,
			Controls: true,
			Muted:    true,
			Fit:      "contain",
		},
	)
	status := uiwidgets.Label(
		"Press Space to play or pause, or drag the timeline to seek.",
		uiwidgets.LabelOpts{},
	)
	// #endregion video
	example.Show("Video playback", 640, 400, video, status)
}

func download(url string) []byte {
	client := http.Client{Timeout: 1500 * time.Millisecond}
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
	if err != nil || len(data) > limit || len(data) < 8 || string(data[4:8]) != "ftyp" {
		return nil
	}

	return data
}

func alternate() {
	// #region video-alternate
	const url = "https://interactive-examples.mdn.mozilla.net/media/cc0-videos/friday.mp4"
	var files fs.FS = videoclip.Files
	message := "Remote clip unavailable. Press Play for the embedded clip."
	if clip := download(url); clip != nil {
		files = fstest.MapFS{
			"sample.mp4": {Data: clip},
			"poster.png": {Data: poster},
		}
		message = "Press Play to watch the remote clip."
	}
	video := media.Video(
		"sample.mp4",
		media.VideoOpts{
			FS:       files,
			Fill:     true,
			Autoplay: new(false),
			Controls: true,
			Muted:    true,
			Poster:   "poster.png",
			Fit:      "cover",
		},
	)
	status := uiwidgets.Label(message, uiwidgets.LabelOpts{})
	// #endregion video-alternate
	example.Show("Remote video", 640, 400, video, status)
}
