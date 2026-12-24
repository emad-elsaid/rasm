// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
)

func TestTextPalette(t *testing.T) {
	palette := textPalette(0xe02743, 0x20c77b, TextLinearCoverage)
	require.Equal(t, uint32(0xff20c77b), palette[0])
	require.Equal(t, uint32(0xff509f6d), palette[64])
	require.Equal(t, uint32(0xffe02743), palette[255])
}

func TestPixelFont_Paragraph(t *testing.T) {
	data, err := DefaultFont()
	require.NoError(t, err)

	inter, err := NewPixelFont(data)
	require.NoError(t, err)

	regular, err := NewPixelFont(goregular.TTF)
	require.NoError(t, err)

	t.Run("PixelBudget", func(t *testing.T) {
		pm, err := inter.Paragraph("A", 640, 1024, 0xffffff, 0, 0)
		require.NoError(t, err)
		require.Contains(t, pm.PX, uint32(0xffffffff))

		pm, err = inter.Paragraph("A", 12, 40000, 0xffffff, 0, TextLCD)
		require.NoError(t, err)
		require.Equal(t, 40000, pm.W)

		_, err = inter.Paragraph("A", int(^uint(0)>>1), 2, 0, 0, 0)
		require.Error(t, err)

		_, err = inter.Paragraph("A\nB", 1024, 8192, 0, 0, 0)

		require.Error(t, err)
	})

	for _, size := range []int{12, 14, 16, 18} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			render := func(face *PixelFont, mode Mode) []uint32 {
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
