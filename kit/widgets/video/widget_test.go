// SPDX-License-Identifier: GPL-3.0-or-later

package video

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/internal/videoclip"
	"github.com/emad-elsaid/bui-go/kit"
)

var testRD = kit.NewRenderer()

// drawRig points the shared test renderer at a fresh raster.
func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func writeCachePNG(t *testing.T, w, h int) string {
	t.Helper()

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(16 * x), G: uint8(16 * y), B: 64, A: 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	path := filepath.Join(t.TempDir(), "cache.png")
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o644))

	return path
}

func TestVideo_Measure(t *testing.T) {
	widget := New("", Opt{})
	player := kit.NewVideo("movie.mp4")
	widget.SetVideo(player, kit.FitContain)

	require.Equal(t, kit.RoleVideo, widget.Meta.A11yRole)
	require.Same(t, player, widget.Video())
	require.Equal(t, kit.FitContain, widget.ImageFit)

	width, height := widget.Measure(testRD)
	require.Equal(t, kit.IRound(300*testRD.Px()), width)
	require.Equal(t, kit.IRound(150*testRD.Px()), height)

	widget.SetVideo(nil, 0)
	require.Nil(t, widget.Video())
}

func TestVideo_Poster(t *testing.T) {
	player := kit.NewVideo("missing.mp4")
	player.SetPoster(writeCachePNG(t, 8, 6))
	widget := New("", Opt{})
	widget.SetVideo(player, kit.FitFill)

	width, height := widget.Measure(testRD)
	require.Equal(t, 8, width)
	require.Equal(t, 6, height)

	raster := drawRig(20, 16)
	widget.W, widget.H = 20, 16
	widget.Draw(testRD)
	require.Equal(t, kit.VideoError, player.State())
	require.NotZero(t, pixel(raster, 10, 8)&0xffffff)
}

func TestVideoControlsRects(t *testing.T) {
	t.Run("VideoControlsWithoutAFrame", func(t *testing.T) {
		player := kit.NewVideo("missing.mp4")
		player.SetControls(true)
		widget := New("", Opt{})
		widget.SetVideo(player, kit.FitContain)

		raster := drawRig(220, 120)
		widget.W, widget.H = 220, 120
		widget.Draw(testRD)

		button, _, _, visible := videoControlsRects(widget)
		require.True(t, visible)
		require.NotZero(t, pixel(raster, button.Xmin+button.W()/2, button.Ymin+button.H()/2)&0xffffff)
	})

	t.Run("VideoPlayButton", func(t *testing.T) {
		widget, player := playingVideo(t)
		button, _, _, visible := videoControlsRects(widget)
		require.True(t, visible)

		click := &kit.InputEvent{X: button.Xmin + button.W()/2, Y: button.Ymin + button.H()/2}
		widget.Press(click)
		require.Equal(t, kit.VideoPaused, player.State())
		widget.Press(click)
		require.Equal(t, kit.VideoPlaying, player.State())
	})
}

func playingVideo(t *testing.T) (*Video, *kit.Video) {
	t.Helper()
	player := kit.NewVideoFS(videoclip.Files, "sample.mp4")
	player.SetControls(true)
	require.NoError(t, player.Err())

	widget := New("", Opt{})
	widget.SetVideo(player, kit.FitFill)
	ctx := kit.NewContext(widget)
	t.Cleanup(ctx.Free)
	ctx.Render(gpu.NewRaster(240, 120), 240, 120, true)

	return widget, player
}

func TestVideo_Key(t *testing.T) {
	widget, player := playingVideo(t)
	space := &kit.InputEvent{Keysym: "space"}

	require.Equal(t, 1, widget.Key(space))
	require.Equal(t, kit.VideoPaused, player.State())
	require.Equal(t, 1, widget.Key(space))
	require.Equal(t, kit.VideoPlaying, player.State())
	require.Zero(t, widget.Key(&kit.InputEvent{Keysym: "return"}))
}

func TestVideo_Release(t *testing.T) {
	t.Run("VideoScrubPausesUntilRelease", func(t *testing.T) {
		widget, player := playingVideo(t)
		_, timeline, _, visible := videoControlsRects(widget)
		require.True(t, visible)

		cursor := &kit.InputEvent{X: timeline.Xmin, Y: timeline.Ymin + timeline.H()/2}
		widget.Press(cursor)
		require.Equal(t, kit.VideoPaused, player.State())

		cursor.X += timeline.W() / 2
		widget.Drag(cursor)
		require.InDelta(t, player.Duration().Seconds()/2, player.Time().Seconds(), 0.1)

		widget.Release(cursor)
		require.Equal(t, kit.VideoPlaying, player.State())
	})

	t.Run("VideoSeekRedrawsPausedFrame", func(t *testing.T) {
		widget, player := playingVideo(t)
		ctx := widget.Ctx()
		player.Pause()
		r := gpu.NewRaster(widget.W, widget.H)
		ctx.Render(r, widget.W, widget.H, true)
		firstFrame := pixel(r, 100, 30)

		player.Seek(player.Duration() / 2)
		require.True(t, ctx.NeedsRender())
		ctx.Render(r, widget.W, widget.H, false)
		require.NotEqual(t, firstFrame, pixel(r, 100, 30))
	})
}

func TestNew(t *testing.T) {
	t.Run("VideoFilesystem", func(t *testing.T) {
		video := New("sample.mp4", Opt{FS: videoclip.Files, Autoplay: new(false)})
		require.Equal(t, kit.VideoPaused, video.Video().State())
	})

	t.Run("VideoMappingAndMissingSource", func(t *testing.T) {
		states := make([]int, 0, 2)
		ended := 0
		n := New("clip.mp4", Opt{
			Controls:     true,
			Loop:         true,
			Muted:        true,
			Volume:       new(0.5),
			AudioEffects: true,
			Poster:       "poster.png",
			Fit:          "cover",
			Autoplay:     new(false),
			OnState:      func(s int) { states = append(states, s) },
			OnEnded:      func() { ended++ },
		})
		require.Equal(t, "video", n.Type())
		require.Equal(t, kit.FitCover, n.ImageFit)
		require.True(t, n.Controls())
		require.True(t, n.Loop())
		require.True(t, n.AudioEffects())
		require.Equal(t, "poster.png", n.Poster())
		require.Equal(t, "cover", n.Fit())
		require.False(t, n.Autoplay())

		player := n.Video()
		require.NotNil(t, player)
		require.Equal(t, kit.VideoError, player.State())
		require.True(t, player.Muted())
		require.InDelta(t, 0.5, player.Volume(), 1e-9)
		require.True(t, player.AudioEffects())
		require.NotEmpty(t, states)
		require.Equal(t, kit.VideoError, states[0], "the failed load is reported")
		require.Zero(t, ended)
		_, _, ok := n.ImageSize()
		require.False(t, ok, "no frames are decoded")

		player.Play()
		player.Pause()
		player.Seek(time.Second)
		require.Equal(t, kit.VideoError, player.State())
	})

	t.Run("NilVideo", func(t *testing.T) {
		var video *Video
		require.Equal(t, "contain", video.Fit())
	})

	t.Run("VideoDefaults", func(t *testing.T) {
		empty := New("", Opt{})
		require.Equal(t, "video", empty.Type())
		require.Nil(t, empty.Video())
		require.Equal(t, kit.VideoError, empty.Video().State())
		require.False(t, empty.Controls())
		require.Equal(t, "contain", empty.Fit())
		empty.Video().Play()
		empty.Video().Pause()
		empty.Video().Seek(time.Second)

		require.Equal(t, "fill", New("x", Opt{Fit: "fill"}).Fit())
		require.True(t, New("x", Opt{}).Autoplay())
		require.InDelta(t, 1, New("x", Opt{}).Video().Volume(), 1e-9)
	})
}
