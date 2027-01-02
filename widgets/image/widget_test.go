// SPDX-License-Identifier: GPL-3.0-or-later

package image

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"testing/fstest"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestImage_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	n := rasm.Init(&Image{})
	n.SetImBuf(imbuf.FromRGBA(make([]byte, 4*3*4), 4, 3, 0))

	w, h := n.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	require.InDelta(t, 4, w, 0)
	require.InDelta(t, 3, h, 0)
}

func TestImage_Draw(t *testing.T) {
	t.Run("inherited alpha and explicit tint", func(t *testing.T) {
		rd := rasm.NewRenderer()
		frame := coretest.Frame(rd, 32, 32)
		mark := rasm.Init(&Image{Icon: icons.Checkmark()})
		rasm.Arrange(mark, 0, 0, 32, 32, rd)

		rd.Foreground = color.NRGBA{R: 255}
		rasm.DrawTree(mark, rd)
		require.Equal(t, make([]uint32, 32*32), frame.Pixels())

		mark.Tint = &color.NRGBA{G: 255, A: 255}
		rasm.DrawTree(mark, rd)
		require.NotEqual(t, make([]uint32, 32*32), frame.Pixels())
	})

	t.Run("centered icon", func(t *testing.T) {
		rd := rasm.NewRenderer()
		frame := coretest.Frame(rd, 60, 20)
		mark := rasm.Init(&Image{Icon: icons.Checkmark()})
		rasm.Arrange(mark, 0, 0, 60, 20, rd)
		rasm.DrawTree(mark, rd)

		count := 0

		for i, pixel := range frame.Pixels() {
			if pixel != 0 {
				require.InDelta(t, 30, i%60, 9)

				count++
			}
		}

		require.Positive(t, count)

		clear(frame.Pixels())
		rasm.Arrange(mark, 28, 8, 4, 4, rd)
		rasm.DrawTree(mark, rd)

		for i, pixel := range frame.Pixels() {
			if pixel != 0 {
				require.True(t, mark.Contains(i%60, i/60))
			}
		}

		actual := append([]uint32(nil), frame.Pixels()...)
		clear(frame.Pixels())
		rd.Icon(mark.Icon, 30, 10, nil, 1, 4)
		require.Equal(t, actual, frame.Pixels())
	})

	t.Run("standalone icon ignores text scale", func(t *testing.T) {
		rd := rasm.NewRenderer()

		rd.TextScale = 0.25

		frame := coretest.Frame(rd, 32, 32)
		mark := rasm.Init(&Image{Icon: icons.Checkmark()})
		w, h := rasm.Natural(mark, rd)
		require.InDelta(t, 16, w, 0)
		require.InDelta(t, 16, h, 0)

		rasm.Arrange(mark, 0, 0, w, h, rd)
		mark.Draw(rd)

		small := append([]uint32(nil), frame.Pixels()...)
		clear(frame.Pixels())

		rd.TextScale = 1
		mark.Draw(rd)
		require.Equal(t, frame.Pixels(), small)
		require.NotEqual(t, make([]uint32, 32*32), small)
	})

	t.Run("fit changes without replacing the pixels", func(t *testing.T) {
		n := rasm.Init(&Image{ImageFit: rasm.FitContain})
		frame := imbuf.FromRGBA([]byte{255, 0, 0, 255}, 1, 1, 0)
		n.SetTimedImage(&rasm.TimedImage{Frame: frame}, rasm.FitFill)

		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 12, 4)
		rasm.Arrange(n, 0, 0, 12, 4, rd)
		n.Draw(rd)
		require.NotZero(t, r.Pixels()[0])

		n.ImageFit = rasm.FitContain

		clear(r.Pixels())
		n.Draw(rd)
		require.Zero(t, r.Pixels()[0])
		require.NotZero(t, r.Pixels()[6])
	})

	rd := rasm.NewRenderer()
	path := writeTestPNG(t, color.RGBA{B: 64, A: 255})
	n := rasm.Init(&Image{})
	require.NotNil(t, n)

	ctx := coretest.Bind(n)
	defer ctx.Free()

	ctx.ImageCache().SetBudget(1 << 20)
	n.SetImageSourceFS(nil, path, rasm.FitFill)
	require.Equal(t, rasm.FitFill, n.ImageFit)

	n.X, n.Y, n.W, n.H = 0, 0, 2, 2

	r := gpu.NewRaster(2, 2)
	rd.BeginFrame(r, 2, 2)
	rd.ClipReset(2, 2)
	n.Draw(rd)

	// the synchronous fallback decoded during the draw
	px := r.Pixels()[0]
	require.Equal(t, uint32(0xFF000040), px&0x00FFFFFF|0xFF000000)
	require.Equal(t, 1, ctx.ImageCache().Stats().Decoded)
}

func TestImage_SetHeldFrame(t *testing.T) {
	path := writeTestPNG(t, color.RGBA{R: 255, A: 255})

	root := rasm.Init(&column.Column{})
	ctx := coretest.Bind(root)
	img := rasm.Init(&Image{Source: path, ImageFrame: 1 + 1})
	root.Add(img)
	require.Equal(t, "image", img.Type())
	require.Equal(t, rasm.FitFill, img.ImageFit)
	require.Equal(t, 2, img.ImageFrame)
	require.Equal(t, new(1), img.HeldFrame())

	w, h, ok := img.ImageSize()

	require.True(t, ok)
	require.Equal(t, 2, w)
	require.Equal(t, 2, h)

	raster := gpu.NewRaster(160, 80)
	_, drawErr := ctx.Render(raster, 160, 80, true)
	require.NoError(t, drawErr)

	px := raster.Pixels()[(img.Y+img.H/2)*raster.Width()+(img.X+img.W/2)]
	require.Equal(t, uint32(0xff0000), px&0xffffff, "the image draws its decoded pixels")

	contain := rasm.Init(&Image{Source: path, ImageFit: rasm.FitContain})
	require.Equal(t, rasm.FitContain, contain.ImageFit)
	require.Nil(t, contain.HeldFrame())

	img.SetHeldFrame(nil)
	require.Zero(t, img.ImageFrame)
	img.SetHeldFrame(new(3))
	require.Equal(t, 4, img.ImageFrame)
	img.SetHeldFrame(new(-1))
	require.Zero(t, img.ImageFrame)
	contain.SetSource("")
	require.Equal(t, rasm.FitContain, contain.ImageFit, "a cleared source keeps the fit")
}

func TestParseFit(t *testing.T) {
	require.Equal(t, rasm.FitFill, ParseFit("fill"))
	require.Equal(t, rasm.FitContain, ParseFit("contain"))
	require.Equal(t, rasm.FitCover, ParseFit("cover"))
	require.Equal(t, rasm.FitNone, ParseFit("none"))
	require.Equal(t, rasm.FitScaleDown, ParseFit("scale-down"))
	require.Equal(t, rasm.FitContain, ParseFit("bogus"))
}

func TestImage_SetSource(t *testing.T) {
	t.Run("WidgetFilesystems", func(t *testing.T) {
		files := func(c color.RGBA) fstest.MapFS {
			data, err := os.ReadFile(writeTestPNG(t, c))
			require.NoError(t, err)

			return fstest.MapFS{"pixel.png": {Data: data}}
		}
		red := rasm.Init(&Image{Source: "pixel.png", FS: files(color.RGBA{R: 255, A: 255})})
		blue := rasm.Init(&Image{Source: "pixel.png", FS: files(color.RGBA{B: 255, A: 255})})
		require.Empty(t, blue.Source)
		require.Nil(t, blue.FS)
		blue.SetSource("")
		blue.SetSource("pixel.png")

		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)
		root.Add(red)
		root.Add(blue)

		raster := gpu.NewRaster(160, 80)
		_, drawErr := ctx.Render(raster, 160, 80, true)
		require.NoError(t, drawErr)

		pixel := func(n *Image) uint32 {
			return raster.Pixels()[(n.Y+n.H/2)*raster.Width()+n.X+n.W/2] & 0xffffff
		}
		require.Equal(t, uint32(0xff0000), pixel(red))
		require.Equal(t, uint32(0x0000ff), pixel(blue))
	})

	t.Run("NilImage", func(t *testing.T) {
		var img *Image

		img.SetSource("missing.png")
		img.SetHeldFrame(new(1))
		require.Nil(t, img.HeldFrame())
	})
}

func writeTestPNG(t *testing.T, c color.RGBA) string {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 2, 2))

	for y := range 2 {
		for x := range 2 {
			img.SetRGBA(x, y, c)
		}
	}

	f, err := os.CreateTemp(t.TempDir(), "pixel-*.png")
	require.NoError(t, err)
	require.NoError(t, png.Encode(f, img))
	require.NoError(t, f.Close())

	return f.Name()
}
