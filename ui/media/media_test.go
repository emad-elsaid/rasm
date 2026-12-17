// SPDX-License-Identifier: GPL-3.0-or-later
package media

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/emad-elsaid/bui-go/ui/core/coretest"

	. "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/internal/videoclip"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func writeTestPNG(t *testing.T, c color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))

	for y := range 2 {
		for x := range 2 {
			img.SetRGBA(x, y, c)
		}
	}
	path := filepath.Join(t.TempDir(), "pixel.png")
	f, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, png.Encode(f, img))
	require.NoError(t, f.Close())

	return path
}

func TestImageMappingAndPixel(t *testing.T) {
	path := writeTestPNG(t, color.RGBA{R: 255, A: 255})

	root := Column()
	ctx := coretest.Bind(root)
	img := Image(path, ImageOpts{Fit: "fill", Frame: new(1)})
	root.Add(img)
	require.Equal(t, "image", img.Type())
	require.Equal(t, kit.FitFill, img.ImageFit)
	require.Equal(t, 2, img.ImageFrame)
	require.Equal(t, new(1), ImageFrame(img))
	w, h, ok := ImageSize(img)
	require.True(t, ok)
	require.Equal(t, 2, w)
	require.Equal(t, 2, h)

	raster := gpu.NewRaster(160, 80)
	ctx.Render(raster, 160, 80, true)
	px := raster.Pixels()[(img.Y+img.H/2)*raster.Width()+(img.X+img.W/2)]
	require.Equal(t, uint32(0xff0000), px&0xffffff, "the image draws its decoded pixels")

	contain := Image(path, ImageOpts{})
	require.Equal(t, kit.FitContain, contain.ImageFit, "the upstream default fit")
	require.Nil(t, ImageFrame(contain))
	require.Equal(t, kit.FitCover, Image(path, ImageOpts{Fit: "cover"}).ImageFit)
	require.Equal(t, kit.FitNone, Image(path, ImageOpts{Fit: "none"}).ImageFit)
	require.Equal(t, kit.FitScaleDown, Image(path, ImageOpts{Fit: "scale-down"}).ImageFit)
	require.Equal(t, kit.FitContain, Image(path, ImageOpts{Fit: "bogus"}).ImageFit)

	SetImageFrame(img, nil)
	require.Zero(t, img.ImageFrame)
	SetImageFrame(img, new(3))
	require.Equal(t, 4, img.ImageFrame)
	SetImageFrame(img, new(-1))
	require.Zero(t, img.ImageFrame)
	SetImageSource(img, "")
	require.Equal(t, kit.FitFill, img.ImageFit, "a cleared source keeps the fit")
}

func TestWidgetFilesystems(t *testing.T) {
	files := func(c color.RGBA) fstest.MapFS {
		data, err := os.ReadFile(writeTestPNG(t, c))
		require.NoError(t, err)

		return fstest.MapFS{"pixel.png": {Data: data}}
	}
	red := Image("pixel.png", ImageOpts{FS: files(color.RGBA{R: 255, A: 255})})
	blue := Image("pixel.png", ImageOpts{FS: files(color.RGBA{B: 255, A: 255})})
	SetImageSource(blue, "")
	SetImageSource(blue, "pixel.png")
	video := Video("sample.mp4", VideoOpts{FS: videoclip.Files, Autoplay: new(false)})
	require.Equal(t, kit.VideoPaused, VideoState(video))
	root := Column()
	ctx := coretest.Bind(root)
	root.Add(red)
	root.Add(blue)
	raster := gpu.NewRaster(160, 80)
	ctx.Render(raster, 160, 80, true)
	pixel := func(n *kit.Node) uint32 {
		return raster.Pixels()[(n.Y+n.H/2)*raster.Width()+n.X+n.W/2] & 0xffffff
	}
	require.Equal(t, uint32(0xff0000), pixel(red))
	require.Equal(t, uint32(0x0000ff), pixel(blue))
}

func TestVideoMappingAndMissingSource(t *testing.T) {
	states := make([]int, 0, 2)
	ended := 0
	n := Video("clip.mp4", VideoOpts{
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
	require.True(t, VideoControls(n))
	require.True(t, VideoLoop(n))
	require.True(t, VideoMuted(n))
	require.InDelta(t, 0.5, VideoVolume(n), 1e-9)
	require.True(t, VideoAudioEffects(n))
	require.Equal(t, "poster.png", VideoPoster(n))
	require.Equal(t, "cover", VideoFit(n))
	require.False(t, VideoAutoplay(n))

	player := VideoPlayer(n)
	require.NotNil(t, player)
	require.Equal(t, kit.VideoError, VideoState(n))
	require.Equal(t, kit.VideoError, player.State())
	require.True(t, player.Muted())
	require.InDelta(t, 0.5, player.Volume(), 1e-9)
	require.True(t, player.AudioEffects())
	require.NotEmpty(t, states)
	require.Equal(t, kit.VideoError, states[0], "the failed load is reported")
	require.Zero(t, ended)
	_, _, ok := ImageSize(n)
	require.False(t, ok, "no frames are decoded")

	VideoPlay(n)
	VideoPause(n)
	VideoSeek(n, 1)
	require.Equal(t, kit.VideoError, VideoState(n))
}

func TestVideoDefaults(t *testing.T) {
	empty := Video("", VideoOpts{})
	require.Equal(t, "video", empty.Type())
	require.Nil(t, VideoPlayer(empty))
	require.Equal(t, kit.VideoError, VideoState(empty))
	require.False(t, VideoControls(empty))
	require.Equal(t, "contain", VideoFit(empty))
	VideoPlay(empty)
	VideoPause(empty)
	VideoSeek(empty, 1)

	require.Equal(t, "fill", VideoFit(Video("x", VideoOpts{Fit: "fill"})))
	require.True(t, VideoAutoplay(Video("x", VideoOpts{})))
	require.InDelta(t, 1, VideoVolume(Video("x", VideoOpts{})), 1e-9)
}
