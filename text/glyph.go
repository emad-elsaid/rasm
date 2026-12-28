// SPDX-License-Identifier: GPL-3.0-or-later

// Glyph masks, coverage, metrics and Raster text drawing.

package text

import (
	"bytes"
	"encoding/binary"
	"image"
	"math"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Generation identifies one font registry revision by pointer identity.
type Generation byte

// Apply a separable 1:2:1 blur before blending.
func blurTextMask(mask []byte, width int) {
	for y := 0; y < len(mask); y += width {
		prev := 0

		for x := y; x < y+width-1; x++ {
			v := int(mask[x])

			mask[x] = scalar.ClampByte((prev + 2*v + int(mask[x+1]) + 2) / 4)
			prev = v
		}

		mask[y+width-1] = scalar.ClampByte((prev + 2) / 4)
	}

	for x := range width {
		prev := 0

		for i := x; i < len(mask)-width; i += width {
			v := int(mask[i])

			mask[i] = scalar.ClampByte((prev + 2*v + int(mask[i+width]) + 2) / 4)
			prev = v
		}

		mask[len(mask)-width+x] = scalar.ClampByte((prev + 2) / 4)
	}
}

// blitGlyph composites a glyph using its face's synthetic bold spread and italic shear.
func blitGlyph(dst *image.Gray, mask image.Image, dr image.Rectangle, baseline int, face *fontFace) {
	blitScaled(dst, mask, dr, baseline, face, 1, true)
}

func blitScaled(
	dst *image.Gray,
	mask image.Image,
	dr image.Rectangle,
	baseline int,
	face *fontFace,
	scale int,
	gamma bool,
) {
	mh := dst.Rect.Dy()
	gw, gh := dr.Dx(), dr.Dy()

	if gw <= 0 || gh <= 0 {
		return
	}

	smear := int(face.embolden+0.5) * scale
	shear := float32(0)

	if face.synth&FontItalic != 0 {
		shear = 0.2 * float32(scale)
	}

	for y := range gh {
		my := dr.Min.Y + y
		if my < 0 || my >= mh {
			continue
		}

		// shear about the baseline, splitting coverage between two pixels
		sh := float32(baseline-my) * shear
		si := int(math.Floor(float64(sh)))
		fr := int((sh - float32(si)) * 256)

		for x := range gw + smear {
			c := smearedCoverage(mask, x, y, gw, smear)
			if gamma {
				c = int(textGamma[c])
			}

			if c == 0 {
				continue
			}

			mx := dr.Min.X + x + si
			hi := (c * fr) >> 8
			lo := c - hi
			addCoverage(dst, mx, my, lo)

			if hi != 0 {
				addCoverage(dst, mx+1, my, hi)
			}
		}
	}
}

func smearedCoverage(mask image.Image, x, y, gw, smear int) int {
	c := 0

	for j := 0; j <= smear; j++ {
		sx := x - j
		if sx >= 0 && sx < gw {
			if v := glyphCoverage(mask, sx, y); v > c {
				c = v
			}
		}
	}

	return c
}

// Glyph coverage rounded from 255 * pow(i/255, 1/1.43).
const textGamma = "\x00\x05\x09\x0b\x0e\x10\x13\x15\x17\x19\x1a\x1c\x1e\x20\x22\x23" +
	"\x25\x26\x28\x29\x2b\x2c\x2e\x2f\x31\x32\x34\x35\x36\x38\x39\x3a" +
	"\x3c\x3d\x3e\x40\x41\x42\x43\x45\x46\x47\x48\x49\x4b\x4c\x4d\x4e" +
	"\x4f\x50\x52\x53\x54\x55\x56\x57\x58\x59\x5b\x5c\x5d\x5e\x5f\x60" +
	"\x61\x62\x63\x64\x65\x66\x67\x68\x69\x6a\x6b\x6c\x6d\x6e\x6f\x70" +
	"\x71\x72\x73\x74\x75\x76\x77\x78\x79\x7a\x7b\x7c\x7d\x7e\x7f\x80" +
	"\x81\x82\x83\x84\x85\x85\x86\x87\x88\x89\x8a\x8b\x8c\x8d\x8e\x8f" +
	"\x8f\x90\x91\x92\x93\x94\x95\x96\x97\x97\x98\x99\x9a\x9b\x9c\x9d" +
	"\x9d\x9e\x9f\xa0\xa1\xa2\xa3\xa3\xa4\xa5\xa6\xa7\xa8\xa8\xa9\xaa" +
	"\xab\xac\xad\xad\xae\xaf\xb0\xb1\xb2\xb2\xb3\xb4\xb5\xb6\xb6\xb7" +
	"\xb8\xb9\xba\xba\xbb\xbc\xbd\xbe\xbe\xbf\xc0\xc1\xc2\xc2\xc3\xc4" +
	"\xc5\xc6\xc6\xc7\xc8\xc9\xc9\xca\xcb\xcc\xcd\xcd\xce\xcf\xd0\xd0" +
	"\xd1\xd2\xd3\xd3\xd4\xd5\xd6\xd6\xd7\xd8\xd9\xd9\xda\xdb\xdc\xdc" +
	"\xdd\xde\xdf\xdf\xe0\xe1\xe2\xe2\xe3\xe4\xe5\xe5\xe6\xe7\xe7\xe8" +
	"\xe9\xea\xea\xeb\xec\xed\xed\xee\xef\xef\xf0\xf1\xf2\xf2\xf3\xf4" +
	"\xf4\xf5\xf6\xf7\xf7\xf8\xf9\xf9\xfa\xfb\xfb\xfc\xfd\xfe\xfe\xff"

func glyphCoverage(m image.Image, x, y int) int {
	if a, ok := m.(*image.Alpha); ok {
		if !image.Pt(x, y).In(a.Rect) {
			return 0
		}

		return int(a.Pix[a.PixOffset(x, y)])
	}

	if !image.Pt(x, y).In(m.Bounds()) {
		return 0
	}

	_, _, _, al := m.At(x, y).RGBA()

	return int(al >> 8)
}

func addCoverage(dst *image.Gray, x, y, c int) {
	if c <= 0 || x < 0 || y < 0 {
		return
	}

	if x >= dst.Rect.Dx() || y >= dst.Rect.Dy() {
		return
	}

	i := y*dst.Stride + x

	dst.Pix[i] = scalar.ClampByte(int(dst.Pix[i]) + c)
}

func cropGlyph(pix []byte, stride, x0, y0, x1, y1 int) Glyph {
	g := Glyph{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}

	g.Mask = make([]byte, g.W*g.H)

	for y := range g.H {
		start := (g.Y+y)*stride + g.X
		copy(g.Mask[y*g.W:], pix[start:start+g.W])
	}

	return g
}

// glyphsOverlap reports whether two masks share a nonzero pixel.
func glyphsOverlap(g []Glyph) bool {
	for i := 1; i < len(g); i++ {
		a := g[i]
		for j := range i {
			b := g[j]
			x0 := max(a.X, b.X)
			y0 := max(a.Y, b.Y)
			x1 := min(a.X+a.W, b.X+b.W)
			y1 := min(a.Y+a.H, b.Y+b.H)

			if x0 >= x1 || y0 >= y1 {
				continue
			}

			if masksShareInk(a, b, x0, y0, x1, y1) {
				return true
			}
		}
	}

	return false
}

// masksShareInk reports one pixel with nonzero coverage in both glyph masks.
func masksShareInk(a, b Glyph, x0, y0, x1, y1 int) bool {
	for y := y0; y < y1; y++ {
		ar := a.Mask[(y-a.Y)*a.W+(x0-a.X) : (y-a.Y)*a.W+(x1-a.X)]

		br := b.Mask[(y-b.Y)*b.W+(x0-b.X) : (y-b.Y)*b.W+(x1-b.X)]
		for k, av := range ar {
			if av != 0 && br[k] != 0 {
				return true
			}
		}
	}

	return false
}

// inkBounds returns the tight bounds of non-zero coverage, if any.
func inkBounds(img *image.Gray) (x0, y0, x1, y1 int, ok bool) {
	x0, y0 = img.Rect.Max.X, img.Rect.Max.Y

	x1, y1 = img.Rect.Min.X, img.Rect.Min.Y
	for y := range img.Rect.Dy() {
		row := img.Pix[y*img.Stride : y*img.Stride+img.Rect.Dx()]
		for x, v := range row {
			if v == 0 {
				continue
			}

			x0, y0 = min(x0, x), min(y0, y)
			x1, y1 = max(x1, x+1), max(y1, y+1)
		}
	}

	return x0, y0, x1, y1, x1 > x0 && y1 > y0
}

// faceVmetrics prefers Windows ascent and descent, then typographic metrics, then the face defaults.
func faceVmetrics(f *fontFace) (ascent, height int) {
	if f == nil {
		return 0, 0
	}

	px := float64(f.ppem) / 64
	if a, d, _, units := faceUnits(f); units > 0 {
		upem := float64(units)
		asc := int(math.Ceil(float64(a)*px/upem - 0.01))
		des := int(math.Ceil(float64(d)*px/upem - 0.01))

		return asc, asc + des
	}

	m := f.face.Metrics()
	a := ceil26(m.Ascent)

	return a, a + ceil26(m.Descent)
}

func faceUnits(f *fontFace) (ascent, descent, lineGap, unitsPerEm int) {
	if f.data == nil || f.sfnt == nil {
		return 0, 0, 0, 0
	}

	ta, td, g, wa, wd, ok := os2Metrics(f.data, f.index)
	if !ok {
		return 0, 0, 0, 0
	}

	units := int(f.sfnt.UnitsPerEm())
	if wa > 0 || wd > 0 {
		return wa, wd, g, units
	}

	return ta, -td, g, units
}

// os2Metrics reads typographic metrics at offsets 68–72 and Windows ascent and descent at 74–76.
func os2Metrics(data []byte, index int) (typoAsc, typoDesc, typoGap, winAsc, winDesc int, ok bool) {
	r := bytes.NewReader(data)
	offsets := fontFaceOffsets(r)

	if index < 0 || index >= len(offsets) {
		return 0, 0, 0, 0, 0, false
	}

	off := int64(offsets[index])
	hdr := readAt(r, off, 12)

	if hdr == nil {
		return 0, 0, 0, 0, 0, false
	}

	nt := int(be16(hdr[4:]))
	if nt == 0 {
		return 0, 0, 0, 0, 0, false
	}

	dir := readAt(r, off+12, nt*16)
	if dir == nil {
		return 0, 0, 0, 0, 0, false
	}

	for k := range nt {
		t := dir[k*16:]
		if string(t[:4]) != "OS/2" {
			continue
		}

		n := min(int(be32(t[12:])), 78)
		if n < 74 {
			return 0, 0, 0, 0, 0, false
		}

		buf := readAt(r, int64(be32(t[8:])), n)
		if buf == nil {
			return 0, 0, 0, 0, 0, false
		}

		var typo [3]int16

		if _, err := binary.Decode(buf[68:], binary.BigEndian, &typo); err != nil {
			return 0, 0, 0, 0, 0, false
		}

		ta, td, tg := int(typo[0]), int(typo[1]), int(typo[2])

		if n >= 78 {
			return ta, td, tg, int(be16(buf[74:])), int(be16(buf[76:])), true
		}

		return ta, td, tg, 0, 0, true
	}

	return 0, 0, 0, 0, 0, false
}

// Glyph is a cropped coverage mask positioned relative to the run mask.
type Glyph struct {
	R      rune
	ID     uint16
	PhaseY uint8
	Face   *byte  // Opaque sized and styled face identity for shaped glyphs.
	Joined string // Exact coverage for inseparable shaped glyphs.
	X, Y   int
	W, H   int
	Phase  int
	Mask   []byte
}
