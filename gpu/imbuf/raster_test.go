// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDecodeRaster(t *testing.T) {
	palette := color.Palette{color.RGBA{R: 255, A: 255}, color.Black}
	frame := image.NewPaletted(image.Rect(3, 3, 5, 5), palette)

	var data bytes.Buffer

	require.NoError(t, gif.EncodeAll(&data, &gif.GIF{
		Image: []*image.Paletted{frame}, Delay: []int{0},
		Config: image.Config{ColorModel: palette, Width: 8, Height: 8},
	}))

	ib, err := decodeRaster(data.Bytes(), ImagePlan{IW: 8, IH: 8})

	require.NoError(t, err)
	require.Equal(t, 8, ib.X)
	require.Equal(t, 8, ib.Y)
	require.Zero(t, ib.Rect[0])
	require.Equal(t, uint32(0xffff0000), ib.Rect[3*8+3])
}
