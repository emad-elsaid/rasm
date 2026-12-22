// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"errors"
	"image"
	"math"
	"strings"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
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
	if !textAreaFits(width, px) {
		return nil, errors.New("invalid text size or width")
	}

	stride := px + px/2
	count := strings.Count(text, "\n") + 1

	if count > textPixelBudget/width/stride {
		return nil, errors.New("text pixmap too large")
	}

	height := count * stride
	scale := 1

	if mode&TextLCD != 0 {
		scale = 3
	}

	f.path.Reset(width*scale, height)

	i := 0
	for line := range strings.SplitSeq(text, "\n") {
		if err := f.trace(line, px, i*stride+px, scale, mode); err != nil {
			return nil, err
		}

		i++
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

	pen := int64(fixed.I(px / 3))

	var prev truetype.Index

	ppem := fixed.I(px)
	load := ppem

	if ppem > 1<<15 {
		load = fixed.Int26_6(f.face.FUnitsPerEm())
		hint = font.HintingNone
	}

	rescale := func(v fixed.Int26_6) int64 {
		return int64(v) * int64(ppem) / int64(load)
	}

	for i, r := range line {
		index := f.face.Index(r)
		if err := f.glyph.Load(f.face, load, index, hint); err != nil {
			return err
		}

		if load != ppem {
			if err := f.rescalePoints(rescale); err != nil {
				return err
			}
		}

		if i > 0 {
			pen += rescale(f.face.Kern(load, prev, index))
		}

		origin := pen
		if mode&(TextSnap|TextWholeAdvances) != 0 {
			origin = (pen + 32) &^ 63
		}

		f.outline(float32(origin)/64, float32(baseline), float32(scale))

		// Keep spacing independent of the hinter's rounded advance.
		advance := rescale(f.face.HMetric(load, index).AdvanceWidth)

		if mode&TextWholeAdvances != 0 {
			pen = origin
			advance = (advance + 32) &^ 63
		}

		pen += advance

		prev = index
	}

	return nil
}

func (f *PixelFont) rescalePoints(rescale func(fixed.Int26_6) int64) error {
	for i, p := range f.glyph.Points {
		x, y := rescale(p.X), rescale(p.Y)
		if x < math.MinInt32 || x > math.MaxInt32 || y < math.MinInt32 || y > math.MaxInt32 {
			return errors.New("scaled glyph point out of range")
		}

		f.glyph.Points[i].X = fixed.Int26_6(x)
		f.glyph.Points[i].Y = fixed.Int26_6(y)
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
