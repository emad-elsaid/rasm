// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "github.com/emad-elsaid/rasm/text"

// PixelFont renders opaque paragraphs into GPU pixmaps.
type PixelFont text.PixelFont

// NewPixelFont parses a TrueType font and retains its backing bytes.
func NewPixelFont(data []byte) (*PixelFont, error) {
	f, err := text.NewPixelFont(data)

	return (*PixelFont)(f), err
}

// Paragraph renders newline-separated lines into a fixed-width pixmap.
func (f *PixelFont) Paragraph(s string, px, width int, fg, bg uint32, mode TextMode) (*Pixmap, error) {
	p, err := (*text.PixelFont)(f).Paragraph(s, px, width, fg, bg, mode)
	if err != nil {
		return nil, err
	}

	return &Pixmap{W: p.W, H: p.H, PX: p.PX}, nil
}
