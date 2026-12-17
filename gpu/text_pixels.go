// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"errors"
	"image"
	"strings"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// TextMode selects paragraph rendering or can be ORed into font flags as an int.
type TextMode uint

// Paragraph rendering flags can be combined; zero uses fractional grayscale with gamma correction.
const (
	TextMonochrome     TextMode = 1 << (16 + iota) // Threshold coverage instead of smoothing edges.
	TextWholeAdvances                              // Round each advance before accumulating the next position.
	TextLinearCoverage                             // Skip the Blender coverage curve.
	TextSnap                                       // Round glyph origins without changing the accumulated width.
	TextHint                                       // Execute the font's TrueType instructions at the requested size.
	TextLCD                                        // Filter horizontal RGB stripes; display at 1:1 on an RGB panel.
	TextModeMask       = TextMonochrome | TextWholeAdvances | TextLinearCoverage | TextSnap | TextHint | TextLCD
)

// PixelFont renders trusted TrueType assets using a reusable, single-threaded rasterizer.
type PixelFont struct {
	face  *truetype.Font
	glyph truetype.GlyphBuf
	path  vector.Rasterizer
	mask  image.Alpha
}

// NewPixelFont parses a TrueType font and retains its backing bytes.
func NewPixelFont(data []byte) (*PixelFont, error) {
	f, err := truetype.Parse(data)
	if err != nil {
		return nil, err
	}

	return &PixelFont{face: f}, nil
}

// Paragraph rasterizes newline-separated text at 1:1 into an opaque pixmap using 0xRRGGBB colors.
func (f *PixelFont) Paragraph(text string, px, width int, fg, bg uint32, mode TextMode) (*Pixmap, error) {
	if px < 1 || px > 512 || width < 1 || width > 32768 {
		return nil, errors.New("invalid text size or width")
	}
	stride := px + px/2
	count := strings.Count(text, "\n") + 1
	if count > (1<<24)/width/stride {
		return nil, errors.New("text pixmap too large")
	}
	height := count * stride
	scale := 1
	if mode&TextLCD != 0 {
		scale = 3
	}
	f.path.Reset(width*scale, height)

	for i, line := range strings.Split(text, "\n") {
		if err := f.trace(line, px, i*stride+px, scale, mode); err != nil {
			return nil, err
		}
	}

	bounds := image.Rect(0, 0, width*scale, height)
	n := bounds.Dx() * height
	if cap(f.mask.Pix) < n {
		f.mask.Pix = make([]byte, n)
	}
	f.mask.Pix = f.mask.Pix[:n]
	f.mask.Stride, f.mask.Rect = bounds.Dx(), bounds
	clear(f.mask.Pix)
	f.path.Draw(&f.mask, bounds, image.Opaque, image.Point{})
	pm := &Pixmap{W: width, H: height, PX: make([]uint32, width*height)}
	palette := textPalette(fg, bg, mode)

	for y := range height {
		row := f.mask.Pix[y*bounds.Dx():][:bounds.Dx()]
		paintTextRow(pm.PX[y*width:][:width], row, &palette, mode)
	}

	return pm, nil
}

func (f *PixelFont) trace(line string, px, baseline, scale int, mode TextMode) error {
	hint := font.HintingNone
	if mode&TextHint != 0 {
		hint = font.HintingFull
	}
	pen := fixed.I(px / 3)
	var prev truetype.Index

	for i, r := range line {
		index := f.face.Index(r)
		if err := f.glyph.Load(f.face, fixed.I(px), index, hint); err != nil {
			return err
		}
		if i > 0 {
			pen += f.face.Kern(fixed.I(px), prev, index)
		}
		origin := pen
		if mode&(TextSnap|TextWholeAdvances) != 0 {
			origin = fixed.I(pen.Round())
		}

		f.outline(flt26(origin), float32(baseline), float32(scale))

		// Keep spacing independent of the hinter's rounded advance.
		advance := f.face.HMetric(fixed.I(px), index).AdvanceWidth
		if mode&TextWholeAdvances != 0 {
			pen = origin
			advance = fixed.I(advance.Round())
		}
		pen += advance
		prev = index
	}

	return nil
}

func (f *PixelFont) outline(x, y, scale float32) {
	start := 0
	for _, end := range f.glyph.Ends {
		f.contour(f.glyph.Points[start:end], x, y, scale)
		start = end
	}
}

func (f *PixelFont) contour(points []truetype.Point, x, y, scale float32) {
	if len(points) == 0 {
		return
	}
	pos := func(p truetype.Point) (float32, float32) {
		return (x + flt26(p.X)) * scale, y - flt26(p.Y)
	}
	last := points[len(points)-1]
	sx, sy := pos(last)
	if last.Flags&1 == 0 {
		ax, ay := pos(points[0])
		if points[0].Flags&1 == 0 {
			sx, sy = (sx+ax)/2, (sy+ay)/2
		} else {
			sx, sy = ax, ay
			points = points[1:]
		}
	}
	f.path.MoveTo(sx, sy)
	var cx, cy float32
	curved := false

	for _, p := range points {
		px, py := pos(p)
		switch {
		case p.Flags&1 == 0:
			if curved {
				f.path.QuadTo(cx, cy, (cx+px)/2, (cy+py)/2)
			}
			cx, cy, curved = px, py, true
		case curved:
			f.path.QuadTo(cx, cy, px, py)
			curved = false
		default:
			f.path.LineTo(px, py)
		}
	}
	if curved {
		f.path.QuadTo(cx, cy, sx, sy)
	}
	f.path.ClosePath()
}

func textPalette(fg, bg uint32, mode TextMode) [256]uint32 {
	var palette [256]uint32
	for i := range palette {
		a := int(correctedCoverage(byte(i), mode))
		palette[i] = blend(bg, fg, uint32(a+(a>>7)), false) | 0xff000000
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

func lcdSample(row []byte, i int) int {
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

	return (v + 6) / 12
}
