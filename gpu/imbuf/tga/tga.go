// SPDX-License-Identifier: GPL-3.0-or-later

// Package tga provides TGA decoding in imbuf.
package tga

import (
	"encoding/binary"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/gpu/imbuf/internal/codec"
)

// tgaHeader is the 18-byte Truevision header.
type tgaHeader struct {
	idLen  int
	cmap   int
	typ    int
	first  int
	length int
	bits   int
	w, h   int
	depth  int
	desc   int
}

// Check TGA last because it has no signature beyond a plausible header.
func isTGA(d []byte) bool {
	if len(d) < 18 {
		return false
	}

	cmap, typ, depth := int(d[1]), int(d[2]), int(d[16])
	typeOK := typ == 1 || typ == 2 || typ == 3 || typ == 9 || typ == 10 || typ == 11
	depthOK := tgaDepthOK(depth)

	return cmap <= 1 && typeOK && depthOK && (d[12]|d[13]) != 0 && (d[14]|d[15]) != 0
}

func tgaTypeOK(t int) bool {
	return t == 1 || t == 2 || t == 3 || t == 9 || t == 10 || t == 11
}

func tgaDepthOK(depth int) bool {
	return depth == 8 || depth == 15 || depth == 16 || depth == 24 || depth == 32
}

// tgaConfig validates the header and palette and locates the first pixel.
func tgaConfig(d []byte) (t tgaHeader, data int, ok bool) {
	if len(d) < 18 {
		return t, 0, false
	}

	t.idLen = int(d[0])
	t.cmap = int(d[1])
	t.typ = int(d[2])
	t.first = int(binary.LittleEndian.Uint16(d[3:5]))
	t.length = int(binary.LittleEndian.Uint16(d[5:7]))
	t.bits = int(d[7])

	t.w = int(binary.LittleEndian.Uint16(d[12:14]))
	t.h = int(binary.LittleEndian.Uint16(d[14:16]))
	t.depth = int(d[16])
	t.desc = int(d[17])

	if t.cmap > 1 || !tgaTypeOK(t.typ) || t.w <= 0 || t.h <= 0 {
		return t, 0, false
	}

	if !tgaDepthOK(t.depth) {
		return t, 0, false
	}

	if t.cmap != 0 {
		if t.first != 0 || t.length > 256 {
			return t, 0, false
		}

		if t.bits != 15 && t.bits != 16 && t.bits != 24 && t.bits != 32 {
			return t, 0, false
		}
	} else if t.first != 0 || t.length != 0 || t.bits != 0 {
		return t, 0, false
	}

	switch t.typ | 8 {
	case 9: // One-byte palette indices regardless of declared depth.
	case 10: // truecolor
		if t.depth != 15 && t.depth != 16 && t.depth != 24 && t.depth != 32 {
			return t, 0, false
		}

	default: // grayscale
		if t.depth != 8 {
			return t, 0, false
		}
	}

	p := 18 + t.idLen
	if p > len(d) {
		return t, 0, false
	}

	if t.cmap != 0 {
		p += ((t.bits + 7) / 8) * t.length
		if p > len(d) {
			return t, 0, false
		}
	}

	return t, p, true
}

// tgaPalette premultiplies the color map and fills unused entries with opaque black.
func tgaPalette(d []byte, t tgaHeader, p int) []uint32 {
	pal := make([]uint32, 256)
	if t.cmap == 0 {
		return pal // An absent palette stays transparent black.
	}

	for i := range pal {
		pal[i] = 0xFF000000
	}

	eb := (t.bits + 7) / 8
	for i := range t.length {
		e := d[p+i*eb:]

		var r, g, b, a uint8

		switch t.bits {
		case 15, 16:
			v := binary.LittleEndian.Uint16(e)

			r = tga5(uint32(v) >> 10)
			g = tga5(uint32(v) >> 5)
			b = tga5(uint32(v))
			a = 255 // Ignore the palette's alpha bit.
		case 24:
			b, g, r, a = e[0], e[1], e[2], 255
		case 32:
			b, g, r, a = e[0], e[1], e[2], e[3]
		}

		pal[i] = imbuf.Premul16(r, g, b, a)
	}

	return pal
}

// tga5 expands a five-bit channel to eight bits.
func tga5(v uint32) uint8 {
	channel := byte(v & 31)

	return channel<<3 | channel>>2
}

// tgaPixel treats 15/16-bit colors as opaque and uses byte four as alpha for 32-bit colors regardless of attribute count.
func tgaPixel(d []byte, t tgaHeader, pal []uint32, p int) (uint32, int, bool) {
	switch t.typ | 8 {
	case 9: // colormapped
		if p >= len(d) {
			return 0, 0, false
		}

		return pal[d[p]], 1, true
	case 10: // truecolor
		switch t.depth {
		case 15, 16:
			if p+2 > len(d) {
				return 0, 0, false
			}

			v := binary.LittleEndian.Uint16(d[p:])
			r := tga5(uint32(v) >> 10)
			g := tga5(uint32(v) >> 5)
			b := tga5(uint32(v))

			return imbuf.Premul16(r, g, b, 255), 2, true
		case 24:
			if p+3 > len(d) {
				return 0, 0, false
			}

			return imbuf.Premul16(d[p+2], d[p+1], d[p], 255), 3, true
		default: // 32
			if p+4 > len(d) {
				return 0, 0, false
			}

			return imbuf.Premul16(d[p+2], d[p+1], d[p], d[p+3]), 4, true
		}

	default: // grayscale
		if p >= len(d) {
			return 0, 0, false
		}

		v := d[p]

		return imbuf.Premul16(v, v, v, 255), 1, true
	}
}

// decodeTGA decodes to premultiplied 0xAARRGGBB, top-down rows.
func decodeTGA(d []byte) *imbuf.ImBuf {
	t, p, ok := tgaConfig(d)
	if !ok {
		return nil
	}

	if t.typ|8 == 9 && t.cmap == 0 {
		return nil // Indexed images require a palette.
	}

	ib := imbuf.NewImBuf(t.w, t.h, 1)
	if ib == nil {
		return nil
	}

	var pal []uint32

	if t.typ|8 == 9 {
		// The color map immediately precedes the pixel data.
		pal = tgaPalette(d, t, p-((t.bits+7)/8)*t.length)
	}

	top := t.desc&0x20 != 0
	right := t.desc&0x10 != 0
	put := func(i int, px uint32) {
		fy, fx := i/t.w, i%t.w
		iy := fy

		if !top {
			iy = t.h - 1 - fy
		}

		ix := fx
		if right {
			ix = t.w - 1 - fx
		}

		ib.Rect[iy*t.w+ix] = px
	}
	n := t.w * t.h
	rle := t.typ == 9 || t.typ == 10 || t.typ == 11

	if !rle {
		for i := range n {
			px, adv, ok := tgaPixel(d, t, pal, p)
			if !ok {
				return nil
			}

			p += adv

			put(i, px)
		}

		return ib
	}

	if !tgaPackets(d, t, pal, p, put) {
		return nil
	}

	return ib
}

func tgaPackets(d []byte, t tgaHeader, pal []uint32, p int, put func(int, uint32)) bool {
	n := t.w * t.h

	i := 0
	for i < n {
		if p >= len(d) {
			return false
		}

		hdr := d[p]
		p++

		cnt := int(hdr&0x7F) + 1

		if i+cnt > n {
			return false
		}

		if i%t.w+cnt > t.w {
			return false // A packet cannot cross a scanline.
		}

		if hdr&0x80 != 0 {
			px, adv, ok := tgaPixel(d, t, pal, p)
			if !ok {
				return false
			}

			p += adv

			for range cnt {
				put(i, px)

				i++
			}

			continue
		}

		for range cnt {
			px, adv, ok := tgaPixel(d, t, pal, p)
			if !ok {
				return false
			}

			p += adv

			put(i, px)

			i++
		}
	}

	return true
}

// Decoder returns the TGA codec.
func Decoder() imbuf.Decoder {
	return codec.Still(imbuf.ImageTGA, isTGA, probe, decodeTGA)
}

func probe(data []byte) (width, height int, valid bool) {
	t, _, ok := tgaConfig(data)

	return t.w, t.h, ok
}
