// Shared colour helpers the kernel and the colour features use.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/gpu"
)

// ParseHex parses #rrggbb or #rrggbbaa, using alpha when the input omits it.
func ParseHex(s string, alpha float32) ([4]float32, bool) {
	s = strings.TrimLeft(s, " #")
	if len(s) != 6 && len(s) != 8 {
		return [4]float32{}, false
	}
	var v [4]uint32
	v[3] = uint32(IRound(alpha * 255))

	for i := range len(s) / 2 {
		u, err := strconv.ParseUint(s[2*i:2*i+2], 16, 8)
		if err != nil {
			return [4]float32{}, false
		}
		v[i] = uint32(u)
	}

	var out [4]float32
	for k := range 4 {
		out[k] = float32(v[k]) / 255
	}

	return out, true
}

// CAtoi skips leading whitespace and parses a signed decimal prefix, returning zero if no digits follow.
func CAtoi(s string) int {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' ||
		s[i] == '\v' || s[i] == '\f') {
		i++
	}
	sign := 1
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		if s[i] == '-' {
			sign = -1
		}
		i++
	}

	v := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		v = v*10 + int(s[i]-'0')
		i++
	}

	return sign * v
}

// OutlineRect draws the theme's regular outline around the node.
func (rd *Renderer) OutlineRect(n *Base) {
	wb := gpu.WidgetBase{
		Rect:      [4]float32{float32(n.X), float32(n.Y), float32(n.W), float32(n.H)},
		Corners:   CnrAll,
		Outline:   RGBA(rd.Theme.Regular.Outline),
		Pixelsize: 1,
	}
	rd.R.WidgetBase(&wb)
}
