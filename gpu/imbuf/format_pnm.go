// PNM: PGM and PPM, ASCII (P2, P3) and binary (P5, P6), 8 or 16 bits.
// Faithful port of kit/intern/image/format_pnm.c (P1 and P4 are not in its
// signature, so neither is here).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

// isPNM is imb_is_a_pnm: a 'P' and 2..6 but not 4, then one ASCII space
// (not \v or \f, unlike the header scanner's is_space).
func isPNM(d []byte) bool {
	return len(d) >= 3 && d[0] == 'P' && d[1] >= '2' && d[1] <= '6' && d[1] != '4' &&
		(d[2] == ' ' || d[2] == '\n' || d[2] == '\r' || d[2] == '\t')
}

// pnmSpace is is_space.
func pnmSpace(c byte) bool {
	return c == ' ' || c == '\n' || c == '\r' || c == '\t' || c == '\v' || c == '\f'
}

// pnmNumber is number: the next decimal number at *p, skipping white space
// and # comments. Nine digits max, as the C reads.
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

// pnmHeader is header: kind ('2'..'6'), size, maxval; data is where
// samples start.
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
	if mv == 0 || mv > 65535 || !validDimensions(int(wv), int(hv)) {
		return 0, 0, 0, 0, 0, false
	}

	return int(d[1]), int(wv), int(hv), int(mv), p + 1, true
}

// decodePNM is imb_load_pnm.
func decodePNM(d []byte) *ImBuf {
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
	ib := NewImBuf(w, h, 1)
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
