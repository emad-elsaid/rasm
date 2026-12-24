// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "github.com/emad-elsaid/rasm/text"

type (
	// TextMode controls glyph coverage and positioning.
	TextMode = text.Mode
	// TextResources owns fonts and caches shared by rendering targets.
	TextResources = text.Resources
	// TextGeneration identifies a font registry revision.
	TextGeneration = text.Generation
	// TextRun is a prepared line of text.
	TextRun = text.Run
	// TextGlyph holds one atlas glyph.
	TextGlyph = text.Glyph
)

// Text flags select rasterization, font style and language.
const (
	TextMonochrome     = text.TextMonochrome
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
	ErrBadFont         = text.ErrBadFont
)

// NewTextResources creates an independent font registry and caches.
func NewTextResources() *TextResources {
	return text.NewResources()
}

// DefaultFont returns a copy of the bundled font.
func DefaultFont() ([]byte, error) {
	return text.DefaultFont()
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
