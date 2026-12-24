// SPDX-License-Identifier: GPL-3.0-or-later

package text

func clampByte(v int) byte {
	return byte(max(0, min(255, v)))
}

// Mode selects paragraph rendering or can be ORed into font flags as an int.
type Mode uint

const textPixelBudget = 1 << 24

func textAreaFits(width, height int) bool {
	return width > 0 && height > 0 && width <= textPixelBudget/height
}

// Paragraph rendering flags can be combined; zero uses fractional grayscale with gamma correction.
const (
	TextMonochrome     Mode = 1 << (16 + iota) // Threshold coverage instead of smoothing edges.
	TextWholeAdvances                          // Round each advance before accumulating the next position.
	TextLinearCoverage                         // Skip coverage gamma correction.
	TextSnap                                   // Round glyph origins without changing the accumulated width.
	TextHint                                   // Execute the font's TrueType instructions at the requested size.
	TextLCD                                    // Filter horizontal RGB stripes; display at 1:1 on an RGB panel.
	ModeMask           = TextMonochrome | TextWholeAdvances | TextLinearCoverage | TextSnap | TextHint | TextLCD
)

func textPalette(fg, bg uint32, mode Mode) [256]uint32 {
	var palette [256]uint32

	for i := range palette {
		a := uint32(correctedCoverage(byte(i), mode))

		a += a >> 7

		palette[i] = 0xff000000

		for shift := 0; shift < 24; shift += 8 {
			channel := (fg>>shift&255)*a + (bg>>shift&255)*(256-a)

			palette[i] |= ((channel + 128) >> 8) << shift
		}
	}

	return palette
}

func correctedCoverage(v byte, mode Mode) byte {
	if mode&TextMonochrome != 0 {
		return (v >> 7) * 255
	}

	if mode&TextLinearCoverage != 0 {
		return v
	}

	return textGamma[v]
}

func paintTextRow(dst []uint32, row []byte, palette *[256]uint32, mode Mode) {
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
