// SPDX-License-Identifier: GPL-3.0-or-later

package theme

// ParseColor is parse_color: #rgb, #rgba, #rrggbb or #rrggbbaa.
func ParseColor(s string) ([4]uint8, bool) {
	var out [4]uint8
	if len(s) < 2 || s[0] != '#' {
		return out, false
	}
	body := s[1:]
	n := len(body)
	if n != 3 && n != 4 && n != 6 && n != 8 {
		return out, false
	}
	var v [8]uint8
	for i := 0; i < n; i++ {
		d, ok := hexDigit(body[i])
		if !ok {
			return out, false
		}
		v[i] = d
	}
	if n <= 4 {
		for i := 0; i < n; i++ {
			out[i] = v[i] * 17
		}
		if n != 4 {
			out[3] = 255
		}
	} else {
		for i := 0; i < n/2; i++ {
			out[i] = v[2*i]*16 + v[2*i+1]
		}
		if n != 8 {
			out[3] = 255
		}
	}
	return out, true
}

func hexDigit(c byte) (uint8, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}
