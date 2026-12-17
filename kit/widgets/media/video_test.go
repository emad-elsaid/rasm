// SPDX-License-Identifier: GPL-3.0-or-later

package media

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/internal/videoclip"
	"github.com/emad-elsaid/bui-go/kit"
)

func TestVideoNode(t *testing.T) {
	widget := NewVideo()
	node := widget.BaseWidget()
	player := kit.NewVideo("movie.mp4")
	node.SetVideo(player, kit.FitContain)

	require.Equal(t, kit.RoleVideo, node.Meta.A11yRole)
	require.Same(t, player, node.Video())
	require.Equal(t, kit.FitContain, node.ImageFit)

	width, height := widget.Measure(testRD)
	require.Equal(t, kit.IRound(300*testRD.Px()), width)
	require.Equal(t, kit.IRound(150*testRD.Px()), height)

	node.SetVideo(nil, 0)
	require.Nil(t, node.Video())
}

func TestVideoPosterOnLoadError(t *testing.T) {
	player := kit.NewVideo("missing.mp4")
	player.SetPoster(writeCachePNG(t, 8, 6))
	widget := NewVideo()
	widget.BaseWidget().SetVideo(player, kit.FitFill)

	width, height := widget.Measure(testRD)
	require.Equal(t, 8, width)
	require.Equal(t, 6, height)

	raster := drawRig(20, 16)
	widget.W, widget.H = 20, 16
	widget.Draw(testRD)
	require.Equal(t, kit.VideoError, player.State())
	require.NotZero(t, pixel(raster, 10, 8)&0xffffff)
}

func TestVideoControlsWithoutAFrame(t *testing.T) {
	player := kit.NewVideo("missing.mp4")
	player.SetControls(true)
	widget := NewVideo()
	widget.BaseWidget().SetVideo(player, kit.FitContain)

	raster := drawRig(220, 120)
	widget.W, widget.H = 220, 120
	widget.Draw(testRD)

	button, _, _, visible := videoControlsRects(widget.BaseWidget())
	require.True(t, visible)
	require.NotZero(t, pixel(raster, button.Xmin+button.W()/2, button.Ymin+button.H()/2)&0xffffff)
}

func playingVideo(t *testing.T) (*Video, *kit.Video) {
	t.Helper()
	player := kit.NewVideoFS(videoclip.Files, "sample.mp4")
	player.SetControls(true)
	require.NoError(t, player.Err())

	widget := NewVideo()
	widget.BaseWidget().SetVideo(player, kit.FitFill)
	ctx := kit.NewContext(widget)
	t.Cleanup(ctx.Free)
	ctx.Render(gpu.NewRaster(240, 120), 240, 120, true)

	return widget, player
}

func TestVideoPlayButton(t *testing.T) {
	widget, player := playingVideo(t)
	button, _, _, visible := videoControlsRects(widget.BaseWidget())
	require.True(t, visible)

	click := &kit.InputEvent{X: button.Xmin + button.W()/2, Y: button.Ymin + button.H()/2}
	widget.Press(click)
	require.Equal(t, kit.VideoPaused, player.State())
	widget.Press(click)
	require.Equal(t, kit.VideoPlaying, player.State())
}

func TestVideoSpaceTogglesPlayback(t *testing.T) {
	widget, player := playingVideo(t)
	space := &kit.InputEvent{Keysym: "space"}

	require.Equal(t, 1, widget.Key(space))
	require.Equal(t, kit.VideoPaused, player.State())
	require.Equal(t, 1, widget.Key(space))
	require.Equal(t, kit.VideoPlaying, player.State())
	require.Zero(t, widget.Key(&kit.InputEvent{Keysym: "return"}))
}

func TestVideoScrubPausesUntilRelease(t *testing.T) {
	widget, player := playingVideo(t)
	_, timeline, _, visible := videoControlsRects(widget.BaseWidget())
	require.True(t, visible)

	cursor := &kit.InputEvent{X: timeline.Xmin, Y: timeline.Ymin + timeline.H()/2}
	widget.Press(cursor)
	require.Equal(t, kit.VideoPaused, player.State())

	cursor.X += timeline.W() / 2
	widget.Drag(cursor)
	require.InDelta(t, player.Duration()/2, player.Time(), 0.1)

	widget.Release(cursor)
	require.Equal(t, kit.VideoPlaying, player.State())
}

func TestVideoSeekRedrawsPausedFrame(t *testing.T) {
	widget, player := playingVideo(t)
	ctx := widget.Ctx()
	player.Pause()
	ctx.Render(ctx.Raster, widget.W, widget.H, false)
	firstFrame := pixel(ctx.Raster, 100, 30)

	player.Seek(player.Duration() / 2)
	require.True(t, ctx.NeedsRender())
	ctx.Render(ctx.Raster, widget.W, widget.H, false)
	require.NotEqual(t, firstFrame, pixel(ctx.Raster, 100, 30))
}
