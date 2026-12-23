// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"github.com/golang/freetype/truetype"
)

// TextMode selects paragraph rendering or can be ORed into font flags as an int.
type TextMode uint

const textPixelBudget = 1 << 24

func textAreaFits(width, height int) bool {
	return width > 0 && height > 0 && width <= textPixelBudget/height
}

// Paragraph rendering flags can be combined; zero uses fractional grayscale with gamma correction.
const (
	TextMonochrome     TextMode = 1 << (16 + iota) // Threshold coverage instead of smoothing edges.
	TextWholeAdvances                              // Round each advance before accumulating the next position.
	TextLinearCoverage                             // Skip coverage gamma correction.
	TextSnap                                       // Round glyph origins without changing the accumulated width.
	TextHint                                       // Execute the font's TrueType instructions at the requested size.
	TextLCD                                        // Filter horizontal RGB stripes; display at 1:1 on an RGB panel.
	TextModeMask       = TextMonochrome | TextWholeAdvances | TextLinearCoverage | TextSnap | TextHint | TextLCD
)

// NewPixelFont parses a TrueType font and retains its backing bytes.
func NewPixelFont(data []byte) (*PixelFont, error) {
	f, err := truetype.Parse(data)
	if err != nil {
		return nil, err
	}

	return &PixelFont{face: f}, nil
}

func textPalette(fg, bg uint32, mode TextMode) [256]uint32 {
	var palette [256]uint32

	for i := range palette {
		a := uint32(correctedCoverage(byte(i), mode))

		palette[i] = blend(bg, fg, a+(a>>7), false) | 0xff000000
	}

	return palette
}

func correctedCoverage(v byte, mode TextMode) byte {
	if mode&TextMonochrome != 0 {
		return (v >> 7) * 255
	}

	if mode&TextLinearCoverage != 0 {
		return v
	}

	return textGamma[v]
}

func paintTextRow(dst []uint32, row []byte, palette *[256]uint32, mode TextMode) {
	if mode&TextLCD == 0 {
		for i, v := range row {
			dst[i] = palette[v]
		}

		return
	}

	for i := range dst {
		j := 3 * i

		dst[i] = palette[lcdSample(row, j)]&0xffff0000 |
			palette[lcdSample(row, j+1)]&0xff00 | palette[lcdSample(row, j+2)]&0xff
	}
}

func lcdSample(row []byte, i int) byte {
	// Five taps with equal total weight on each RGB phase suppress color fringes.
	v := 4 * int(row[i])
	for d := 1; d <= 2; d++ {
		if i >= d {
			v += (5 - 2*d) * int(row[i-d])
		}

		if i+d < len(row) {
			v += (5 - 2*d) * int(row[i+d])
		}
	}

	return clampByte((v + 6) / 12)
}
