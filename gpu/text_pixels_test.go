// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
)

func TestPreparedTextModes(t *testing.T) {
	const mode = int(TextSnap | TextLCD)
	run, width := PrepareText("", mode, 15, "library")
	require.NotEmpty(t, run.LCDMask())
	gray, grayWidth := PrepareText("", int(TextSnap), 15, "library")
	require.Equal(t, width, grayWidth)
	require.Empty(t, gray.LCDMask())
	target := NewRaster(110, 28)
	src := NewRaster(110, 28)
	src.AttachSink(NewSoftwareBackend(target).Sink())
	src.SetFont("", FontItalic)
	ink := [4]float32{1, 1, 1, 1}
	src.DrawTextRun(2, 20, run, ink)
	ref := NewRaster(110, 28)
	ref.DrawTextRun(2, 20, run, ink)
	require.Equal(t, ref.Pixels(), target.Pixels())
	require.Equal(t, FontItalic, target.fontFlags)

	for _, r := range []*Raster{src, ref} {
		r.SetAlpha(true)
		r.Clear(0, 0, 110, 28)
	}
	src.DrawTextRun(2, 20, run, ink)
	ref.DrawTextRun(2, 20, gray, ink)
	require.Equal(t, ref.Pixels(), target.Pixels())
}

func TestParagraphCoverage(t *testing.T) {
	data, err := DefaultFont()
	require.NoError(t, err)
	inter, err := NewPixelFont(data)
	require.NoError(t, err)
	regular, err := NewPixelFont(goregular.TTF)
	require.NoError(t, err)

	for _, size := range []int{12, 14, 16, 18} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			render := func(face *PixelFont, mode TextMode) []uint32 {
				pm, err := face.Paragraph("Little hills\nMoonlight", size, 140, 0xffffff, 0, mode)
				require.NoError(t, err)

				return pm.PX
			}
			gray := render(inter, 0)
			linear := render(inter, TextLinearCoverage)
			mono := render(inter, TextMonochrome)
			lcd := render(inter, TextLCD)
			colored := func(p uint32) bool {
				return p&255 != (p>>8)&255 || p&255 != (p>>16)&255
			}
			require.False(t, slices.ContainsFunc(gray, colored))
			require.True(t, slices.ContainsFunc(lcd, colored))
			require.False(t, slices.Equal(gray, linear))

			for i, v := range gray {
				if v < linear[i] || (mono[i] != 0xff000000 && mono[i] != 0xffffffff) {
					t.Fatalf("invalid coverage at pixel %d", i)
				}
			}
			require.False(t, slices.Equal(render(regular, 0), render(regular, TextHint)))
			require.True(t, slices.Equal(gray, render(inter, 0)))
		})
	}
}
