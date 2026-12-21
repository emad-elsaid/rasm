// SPDX-License-Identifier: GPL-3.0-or-later

// Package pnm provides PNM decoding in imbuf.
package pnm

import (
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/gpu/imbuf/internal/codec"
)

// The signature accepts P2, P3, P5 or P6 followed by whitespace other than vertical tab or form feed.
func isPNM(d []byte) bool {
	return len(d) >= 3 && d[0] == 'P' && d[1] >= '2' && d[1] <= '6' && d[1] != '4' &&
		(d[2] == ' ' || d[2] == '\n' || d[2] == '\r' || d[2] == '\t')
}

func pnmSpace(c byte) bool {
	return c == ' ' || c == '\n' || c == '\r' || c == '\t' || c == '\v' || c == '\f'
}

// pnmNumber skips whitespace and line comments before reading up to nine decimal digits.
func pnmNumber(d []byte, p *int) (uint32, bool) {
	for *p < len(d) && (pnmSpace(d[*p]) || d[*p] == '#') {
		if d[*p] == '#' {
			for *p < len(d) && d[*p] != '\n' {
				*p++
			}
		} else {
			*p++
		}
	}

	var v uint64

	digits := 0
	for *p < len(d) && d[*p] >= '0' && d[*p] <= '9' && digits < 9 {
		v = v*10 + uint64(d[*p]-'0')
		*p++

		digits++
	}

	return uint32(v), digits > 0
}

// pnmHeader locates the samples after the image kind, dimensions and maximum value.
func pnmHeader(d []byte) (kind, w, h, maxval, data int, ok bool) {
	p := 2

	if !isPNM(d) {
		return 0, 0, 0, 0, 0, false
	}

	wv, okw := pnmNumber(d, &p)
	hv, okh := pnmNumber(d, &p)
	mv, okm := pnmNumber(d, &p)

	if !okw || !okh || !okm || p >= len(d) {
		return 0, 0, 0, 0, 0, false
	}

	if mv == 0 || mv > 65535 || !imbuf.ValidDimensions(int(wv), int(hv)) {
		return 0, 0, 0, 0, 0, false
	}

	return int(d[1]), int(wv), int(hv), int(mv), p + 1, true
}

func decodePNM(d []byte) *imbuf.ImBuf {
	kind, w, h, maxval, p, ok := pnmHeader(d)
	if !ok {
		return nil
	}

	color := kind == '3' || kind == '6'
	ascii := kind == '2' || kind == '3'
	channels := 1

	if color {
		channels = 3
	}

	bytes := 1
	if maxval > 255 {
		bytes = 2
	}

	n := w * h * channels
	if !ascii && len(d)-p < n*bytes {
		return nil // truncated
	}

	if ascii && n > (len(d)+1)/2 { // each ASCII sample takes at least 2 bytes
		return nil
	}

	ib := imbuf.NewImBuf(w, h, 1)
	if ib == nil {
		return nil
	}

	var s [3]uint32

	for i := range w * h {
		for c := range channels {
			s[c] = min(pnmSample(d, &p, ascii, bytes), uint32(maxval))
			s[c] = (s[c]*255 + uint32(maxval)/2) / uint32(maxval)
		}

		if !color {
			s[1], s[2] = s[0], s[0]
		}

		ib.Rect[i] = 0xFF000000 | s[0]<<16 | s[1]<<8 | s[2]
	}

	return ib
}

func pnmSample(d []byte, p *int, ascii bool, size int) uint32 {
	if ascii {
		v, ok := pnmNumber(d, p)
		if !ok {
			return 0
		}

		return v
	}

	i := *p

	*p += size

	if size == 2 {
		return uint32(d[i])<<8 | uint32(d[i+1])
	}

	return uint32(d[i])
}

// Decoder returns the PNM codec.
func Decoder() imbuf.Decoder {
	return codec.Still(imbuf.ImagePNM, isPNM, probe, decodePNM)
}

func probe(data []byte) (int, int, bool) {
	_, w, h, _, _, ok := pnmHeader(data)

	return w, h, ok
}
