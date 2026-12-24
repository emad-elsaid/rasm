// SPDX-License-Identifier: GPL-3.0-or-later

// Command video displays embedded and downloaded MP4 clips.
package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/internal/videoclip"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/video"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region video
	view := video.New(bytes.NewReader(videoclip.Bytes()), video.Opt{Loop: true})
	// #endregion video
	example.ShowFilled("Video playback", 640, 400, view)
}

// #region download
func download(url string) []byte {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil
	}

	resp, err := http.DefaultClient.Do(req)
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
		example.ShowFilled("Remote video", 640, 400, label.New("Could not download the MDN clip.", label.Opt{}))

		return
	}

	view := video.New(bytes.NewReader(data), video.Opt{Loop: true})
	if view.Video().Err() != nil {
		example.ShowFilled("Remote video", 640, 400, label.New("Could not decode the MDN clip.", label.Opt{}))

		return
	}

	view.SetGeometry(rasm.Geom{Reqh: 1})
	example.ShowFilled("Remote video", 640, 400, view)

	// #endregion video-alternate
}
