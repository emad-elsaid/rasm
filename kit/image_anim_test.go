// Tests for animated image sources (GIF frame clock).
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func writeGIF(t *testing.T) string {
	t.Helper()
	pal := color.Palette{color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}}
	frame := func(c color.Color) *image.Paletted {
		img := image.NewPaletted(image.Rect(0, 0, 4, 4), pal)
		for i := range img.Pix {
			if c == pal[0] {
				img.Pix[i] = 0
			} else {
				img.Pix[i] = 1
			}
		}
		return img
	}
	g := &gif.GIF{
		Image: []*image.Paletted{frame(pal[0]), frame(pal[1])},
		Delay: []int{5, 5},
	}
	path := filepath.Join(t.TempDir(), "anim.gif")
	f, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, gif.EncodeAll(f, g))
	require.NoError(t, f.Close())
	return path
}

func TestAnimatedSourcePlays(t *testing.T) {
	path := writeGIF(t)
	src := imageSourceGet(path)
	var info gpu.ImageInfo
	require.True(t, imageSourceInfo(src, &info))
	a := imageSourceAnim(src)
	require.NotNil(t, a, "the GIF opens as an animation")
	require.NotNil(t, src.animFrame)
	require.True(t, imageAnimating())
	require.Greater(t, imageNextDue(nil), 0.0)

	first := src.animFrame.Rect[0]
	src.animDue = 0 // due now
	require.True(t, ImageTick(), "the next frame advanced")
	require.NotEqual(t, first, src.animFrame.Rect[0], "the frame pixels changed")
}
