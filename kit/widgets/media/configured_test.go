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

	"github.com/emad-elsaid/bui-go/kit/coretest"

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

	root := kit.NewColumn()
	ctx := coretest.Bind(root)
	img := NewImageWith(path, ImageOpts{Fit: "fill", Frame: new(1)})
	root.Add(img)
	require.Equal(t, "image", img.Type())
	require.Equal(t, kit.FitFill, img.ImageFit)
	require.Equal(t, 2, img.ImageFrame)
	require.Equal(t, new(1), img.HeldFrame())
	w, h, ok := img.ImageSize()
	require.True(t, ok)
	require.Equal(t, 2, w)
	require.Equal(t, 2, h)

	raster := gpu.NewRaster(160, 80)
	ctx.Render(raster, 160, 80, true)
	px := raster.Pixels()[(img.Y+img.H/2)*raster.Width()+(img.X+img.W/2)]
	require.Equal(t, uint32(0xff0000), px&0xffffff, "the image draws its decoded pixels")

	contain := NewImageWith(path, ImageOpts{})
	require.Equal(t, kit.FitContain, contain.ImageFit, "the upstream default fit")
	require.Nil(t, contain.HeldFrame())
	require.Equal(t, kit.FitCover, NewImageWith(path, ImageOpts{Fit: "cover"}).ImageFit)
	require.Equal(t, kit.FitNone, NewImageWith(path, ImageOpts{Fit: "none"}).ImageFit)
	require.Equal(t, kit.FitScaleDown, NewImageWith(path, ImageOpts{Fit: "scale-down"}).ImageFit)
	require.Equal(t, kit.FitContain, NewImageWith(path, ImageOpts{Fit: "bogus"}).ImageFit)

	img.SetHeldFrame(nil)
	require.Zero(t, img.ImageFrame)
	img.SetHeldFrame(new(3))
	require.Equal(t, 4, img.ImageFrame)
	img.SetHeldFrame(new(-1))
	require.Zero(t, img.ImageFrame)
	img.SetSource("")
	require.Equal(t, kit.FitFill, img.ImageFit, "a cleared source keeps the fit")
}

func TestWidgetFilesystems(t *testing.T) {
	files := func(c color.RGBA) fstest.MapFS {
		data, err := os.ReadFile(writeTestPNG(t, c))
		require.NoError(t, err)

		return fstest.MapFS{"pixel.png": {Data: data}}
	}
	red := NewImageWith("pixel.png", ImageOpts{FS: files(color.RGBA{R: 255, A: 255})})
	blue := NewImageWith("pixel.png", ImageOpts{FS: files(color.RGBA{B: 255, A: 255})})
	blue.SetSource("")
	blue.SetSource("pixel.png")
	video := NewVideoWith("sample.mp4", VideoOpts{FS: videoclip.Files, Autoplay: new(false)})
	require.Equal(t, kit.VideoPaused, video.Video().State())
	root := kit.NewColumn()
	ctx := coretest.Bind(root)
	root.Add(red)
	root.Add(blue)
	raster := gpu.NewRaster(160, 80)
	ctx.Render(raster, 160, 80, true)
	pixel := func(n *Image) uint32 {
		return raster.Pixels()[(n.Y+n.H/2)*raster.Width()+n.X+n.W/2] & 0xffffff
	}
	require.Equal(t, uint32(0xff0000), pixel(red))
	require.Equal(t, uint32(0x0000ff), pixel(blue))
}

func TestVideoMappingAndMissingSource(t *testing.T) {
	states := make([]int, 0, 2)
	ended := 0
	n := NewVideoWith("clip.mp4", VideoOpts{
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
	player.Seek(1)
	require.Equal(t, kit.VideoError, player.State())
}

func TestNilMedia(t *testing.T) {
	var img *Image
	img.SetSource("missing.png")
	img.SetHeldFrame(new(1))
	require.Nil(t, img.HeldFrame())

	var video *Video
	require.Equal(t, "contain", video.Fit())
}

func TestVideoDefaults(t *testing.T) {
	empty := NewVideoWith("", VideoOpts{})
	require.Equal(t, "video", empty.Type())
	require.Nil(t, empty.Video())
	require.Equal(t, kit.VideoError, empty.Video().State())
	require.False(t, empty.Controls())
	require.Equal(t, "contain", empty.Fit())
	empty.Video().Play()
	empty.Video().Pause()
	empty.Video().Seek(1)

	require.Equal(t, "fill", NewVideoWith("x", VideoOpts{Fit: "fill"}).Fit())
	require.True(t, NewVideoWith("x", VideoOpts{}).Autoplay())
	require.InDelta(t, 1, NewVideoWith("x", VideoOpts{}).Video().Volume(), 1e-9)
}
