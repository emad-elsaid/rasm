// Radiance HDR (RGBE): the header lines, "-Y h +X w", flat and
// new-style RLE scanlines. Faithful port of
// kit/intern/image/format_hdr.c: scene-linear radiance shown the way
// Blender's "Standard" view transform shows it (clipped to 0..1 and
// sRGB-encoded through a 4096-step table, imb_srgb in imbuf.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

import (
	"bytes"
	"fmt"
	"math"
)

const (
	hdrMinELen = 8 // scanline length limits for the RLE encoding
	hdrMaxELen = 0x7fff
)

// isHDR is imb_is_a_hdr: "#?RADIANCE" or "#?RGBE".
func isHDR(d []byte) bool {
	return len(d) >= 11 && d[0] == '#' && d[1] == '?' &&
		(bytes.HasPrefix(d[2:], []byte("RADIANCE")) || bytes.HasPrefix(d[2:], []byte("RGBE")))
}

// hdrHeader is parse_header: data is the offset of the pixel data.
func hdrHeader(d []byte) (w, h, data int, ok bool) {
	p := 0
	for {
		nl := bytes.IndexByte(d[p:], '\n')
		if nl < 0 {
			return 0, 0, 0, false
		}
		line := d[p : p+nl]
		// the C's len >= 19 gate plus a 15-byte compare needs 22 line bytes
		if len(line) >= 7 && bytes.Equal(line[:7], []byte("FORMAT=")) &&
			(len(line) < 22 || !bytes.Equal(line[7:22], []byte("32-bit_rle_rgbe"))) {
			return 0, 0, 0, false // XYZE: not supported
		}
		p += nl + 1
		if len(line) == 0 {
			break
		}
	}
	nl := bytes.IndexByte(d[p:], '\n')
	if nl < 0 {
		return 0, 0, 0, false
	}
	line := d[p : p+nl]
	if len(line) > 63 {
		line = line[:63] // the C copies into a char[64]
	}
	var hh, ww int
	if n, err := fmt.Sscanf(string(line), "-Y %d +X %d", &hh, &ww); n != 2 || err != nil || !validDimensions(ww, hh) {
		return 0, 0, 0, false
	}

	return ww, hh, p + nl + 1, true
}

// hdrReadScanline is read_scanline: one RGBE scanline into scan
// (w * 4 bytes), the bytes consumed, 0 on error.
func hdrReadScanline(d []byte, scan []byte, w int) int {
	rle := len(d) >= 4 && d[0] == 2 && d[1] == 2 && d[2]&0x80 == 0
	if w < hdrMinELen || w > hdrMaxELen || !rle {
		// flat (uncompressed) scanline
		n := w * 4
		if len(d) < n {
			return 0
		}
		copy(scan, d[:n])

		return n
	}
	if int(d[2])<<8|int(d[3]) != w {
		return 0
	}
	p := 4
	// new RLE: the four components one after the other
	for c := range 4 {
		p = hdrChannel(d, scan, w, c, p)
		if p == 0 {
			return 0
		}
	}

	return p
}

func hdrChannel(d, scan []byte, w, c, p int) int {
	x := 0
	for x < w {
		if p >= len(d) {
			return 0
		}
		code := int(d[p])
		p++
		if code > 128 { // run
			code &= 127
			if p >= len(d) || x+code > w {
				return 0
			}
			v := d[p]
			p++

			for range code {
				scan[4*x+c] = v
				x++
			}
		} else { // literal
			if code == 0 || x+code > w || p+code > len(d) {
				return 0
			}

			for range code {
				scan[4*x+c] = d[p]
				p++
				x++
			}
		}
	}

	return p
}

// imbSRGBSteps is IMB_SRGB_STEPS.
const imbSRGBSteps = 4096

// imbSRGBTable is imb_srgb_table (imbuf.c): scene-linear 0..1 to 8-bit
// sRGB, clipped.
func imbSRGBTable() [imbSRGBSteps + 1]byte {
	var lut [imbSRGBSteps + 1]byte
	for i := 0; i <= imbSRGBSteps; i++ {
		v := float32(i) / float32(imbSRGBSteps)
		var s float32
		if v <= 0.0031308 {
			s = v * 12.92
		} else {
			s = 1.055*float32(math.Pow(float64(v), 1.0/2.4)) - 0.055
		}
		lut[i] = byte(s*255 + 0.5)
	}

	return lut
}

// imbSRGB is imb_srgb: v >= 1 is the table's end, v <= 0 black.
func imbSRGB(lut *[imbSRGBSteps + 1]byte, v float32) uint32 {
	switch {
	case v >= 1:
		return uint32(lut[imbSRGBSteps])
	case v > 0:
		return uint32(lut[int(v*imbSRGBSteps)])
	}

	return 0
}

// decodeHDR is imb_load_hdr.
func decodeHDR(d []byte) *ImBuf {
	w, h, p, ok := hdrHeader(d)
	if !ok {
		return nil
	}
	ib := NewImBuf(w, h, 1)
	if ib == nil {
		return nil
	}
	scan := make([]byte, w*4)
	lut := imbSRGBTable()

	for y := range h {
		n := hdrReadScanline(d[p:], scan, w)
		if n == 0 {
			// truncated: the rest transparent (NewImBuf's words are zero)
			break
		}
		p += n

		dst := ib.Rect[y*w:]
		for x := range w {
			c := scan[4*x:]
			if c[3] == 0 {
				dst[x] = 0xFF000000
				continue
			}
			f := float32(math.Ldexp(1, int(c[3])-(128+8))) // RGBE2FLOAT
			dst[x] = 0xFF000000 |
				imbSRGB(&lut, (float32(c[0])+0.5)*f)<<16 |
				imbSRGB(&lut, (float32(c[1])+0.5)*f)<<8 |
				imbSRGB(&lut, (float32(c[2])+0.5)*f)
		}
	}

	return ib
}
