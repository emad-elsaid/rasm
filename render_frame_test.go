// SPDX-License-Identifier: GPL-3.0-or-later

// Frames sharing an animated image source from several goroutines.

package rasm_test

import (
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	gifcodec "github.com/emad-elsaid/rasm/gpu/imbuf/gif"
	"github.com/emad-elsaid/rasm/widgets/column"
	widgetimage "github.com/emad-elsaid/rasm/widgets/image"
	"github.com/stretchr/testify/require"
)

func TestNewRenderFrame(t *testing.T) {
	path := writeTestGIF(t)

	var wg sync.WaitGroup

	for range 4 {
		wg.Go(func() {
			root := rasm.Init(&column.Column{})
			img := rasm.Init(&widgetimage.Image{})
			img.SetImageSourceFS(nil, path, 0)

			rd := rasm.RendererOf(img)
			rasm.Layout(img, rd, rasm.Tight(32, 32)).At(rd, 0, 0)
			root.Add(img)

			ctx := rasm.NewContext(root)
			ctx.SetImageCache(rasm.NewImageCache(gifcodec.Decoder()))

			defer ctx.Free()

			r := gpu.NewRaster(64, 64)
			for f := range 10 {
				_, drawErr := ctx.Render(r, 64, 64, f == 0)
				require.NoError(t, drawErr)
				ctx.ImageCache().Tick()
			}

			if r.Pixels()[32*64+32] == 0 {
				t.Error("the image drew nothing")
			}
		})
	}

	wg.Wait()
}

func writeTestGIF(t *testing.T) string {
	t.Helper()

	pal := color.Palette{color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}}
	frame := func(idx uint8) *image.Paletted {
		img := image.NewPaletted(image.Rect(0, 0, 4, 4), pal)
		for i := range img.Pix {
			img.Pix[i] = idx
		}

		return img
	}
	g := &gif.GIF{Image: []*image.Paletted{frame(0), frame(1)}, Delay: []int{5, 5}}
	path := filepath.Join(t.TempDir(), "anim.gif")
	f, err := os.Create(filepath.Clean(path))
	require.NoError(t, err)
	require.NoError(t, gif.EncodeAll(f, g))
	require.NoError(t, f.Close())

	return path
}
