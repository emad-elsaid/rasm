// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "github.com/emad-elsaid/rasm/text"

// Text flags select rasterization, font style and language.
const (
	TextWholeAdvances  = text.TextWholeAdvances
	TextLinearCoverage = text.TextLinearCoverage
	TextSnap           = text.TextSnap
	TextHint           = text.TextHint
	TextLCD            = text.TextLCD
	TextModeMask       = text.ModeMask
	FontBold           = text.FontBold
	FontItalic         = text.FontItalic
	FontUnderline      = text.FontUnderline
	FontShadow         = text.FontShadow
	FontHanJA          = text.FontHanJA
	FontHanKO          = text.FontHanKO
	FontLTR            = text.FontLTR
	FontRTL            = text.FontRTL
)

func runPixmap(x, y float32, run *text.Run, ink uint32) (pixmap *Pixmap, left, top float32) {
	pixels, id := run.ImagePixels(ink)
	if pixels == nil {
		return nil, 0, 0
	}

	_, w, h, ox, oy, _ := run.Mask()
	img := &Pixmap{W: w, H: h, PX: pixels, Key: PixmapKey{buffer: id}}

	return img, floorf(x+0.5) - float32(ox), floorf(y+0.5) - float32(oy)
}

func blendLCD(dst, rgb, alpha uint32, mask []byte) uint32 {
	if mask[0]|mask[1]|mask[2] == 0 {
		return dst
	}

	out := dst & 0xff000000

	for i := range 3 {
		a := uint32(mask[i])
		f := alpha * (a + (a >> 7)) >> 8

		out |= blend(dst, rgb, f, false) & (0xff0000 >> (8 * i))
	}

	return out
}
