// SPDX-License-Identifier: GPL-3.0-or-later

// Package qoi provides QOI decoding in imbuf.
package qoi

import (
	"bytes"
	"encoding/binary"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/gpu/imbuf/internal/codec"
)

// qoiEnd is the spec's end marker: seven zero bytes and a one.
const qoiEnd = "\x00\x00\x00\x00\x00\x00\x00\x01"

type qoiHeader struct {
	w, h     int
	channels int
	space    int // 0 for sRGB, 1 for linear; not validated.
}

// isQOI checks for a complete header starting with qoif.
func isQOI(d []byte) bool {
	return len(d) >= 14 && bytes.Equal(d[:4], []byte("qoif"))
}

func qoiHeaderOf(d []byte) (qoiHeader, bool) {
	if !isQOI(d) {
		return qoiHeader{}, false
	}

	h := qoiHeader{
		w:        int(binary.BigEndian.Uint32(d[4:8])),
		h:        int(binary.BigEndian.Uint32(d[8:12])),
		channels: int(d[12]),
		space:    int(d[13]),
	}
	if h.w <= 0 || h.h <= 0 || (h.channels != 3 && h.channels != 4) {
		return qoiHeader{}, false
	}

	return h, true
}

func qoiHash(c [4]byte) int {
	return (int(c[0])*3 + int(c[1])*5 + int(c[2])*7 + int(c[3])*11) % 64
}

// decodeQOI decodes to premultiplied 0xAARRGGBB, top-down rows.
func decodeQOI(d []byte) *imbuf.ImBuf {
	h, ok := qoiHeaderOf(d)
	if !ok {
		return nil
	}

	if !imbuf.ValidDimensions(h.w, h.h) {
		return nil
	}

	if h.w*h.h > 64*len(d) { // QOI packs at most 62 px per byte
		return nil
	}

	ib := imbuf.NewImBuf(h.w, h.h, 1)
	if ib == nil {
		return nil
	}

	var index [64][4]byte

	c := [4]byte{0, 0, 0, 255}
	p := 14
	n := h.w * h.h

	run := 0
	for i := range n {
		if run > 0 {
			run--
		} else {
			c, p, run, ok = qoiChunk(d, p, c, &index)
			if !ok {
				return nil
			}
		}

		a := c[3]
		if h.channels == 3 {
			a = 255 // the header's channels: no alpha in a 3-channel file
		}

		ib.Rect[i] = imbuf.Premul16(c[0], c[1], c[2], a)
	}

	if p+8 > len(d) || string(d[p:p+8]) != qoiEnd {
		return nil // the footer follows the pixels (trailing bytes ignored)
	}

	return ib
}

func qoiChunk(d []byte, p int, c [4]byte, index *[64][4]byte) ([4]byte, int, int, bool) {
	run := 0

	if p >= len(d) {
		return c, 0, 0, false
	}

	b1 := d[p]
	p++

	cache := true

	switch b1 {
	case 0xFE: // RGB: alpha is unchanged
		if p+3 > len(d) {
			return c, 0, 0, false
		}

		c[0], c[1], c[2] = d[p], d[p+1], d[p+2]

		p += 3
	case 0xFF: // RGBA
		if p+4 > len(d) {
			return c, 0, 0, false
		}

		c[0], c[1], c[2], c[3] = d[p], d[p+1], d[p+2], d[p+3]

		p += 4
	default:
		switch b1 & 0xC0 {
		case 0x00: // index
			c = index[b1&0x3F]
		case 0x40: // diff
			c[0] = byte(int(c[0]) + int((b1>>4)&3) - 2)
			c[1] = byte(int(c[1]) + int((b1>>2)&3) - 2)
			c[2] = byte(int(c[2]) + int(b1&3) - 2)
		case 0x80: // luma
			if p >= len(d) {
				return c, 0, 0, false
			}

			b2 := d[p]
			p++

			vg := int(b1&0x3F) - 32

			c[0] = byte(int(c[0]) + vg - 8 + int(b2>>4))
			c[1] = byte(int(c[1]) + vg)
			c[2] = byte(int(c[2]) + vg - 8 + int(b2&0x0F))
		default: // run
			run = int(b1 & 0x3F)
			cache = false // A run repeats the previous pixel without updating the index.
		}
	}

	if cache {
		index[qoiHash(c)] = c
	}

	return c, p, run, true
}

// Decoder returns the QOI codec.
func Decoder() imbuf.Decoder {
	return codec.Still(imbuf.ImageQOI, isQOI, probe, decodeQOI)
}

func probe(data []byte) (int, int, bool) {
	h, ok := qoiHeaderOf(data)

	return h.w, h.h, ok
}
