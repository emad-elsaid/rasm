// SVG: the root element's CSS size (width/height with units, else the
// viewBox, else 300 x 150) and rasterization with oksvg + rasterx, the
// substitution for nanosvg (AGENTS.md). Port of
// kit/intern/image/format_svg.c: vector flag, no pixels in the header,
// transparent background, premultiplied output.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

import (
	"bytes"
	"image"
	"math"
	"strconv"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// isSVG is imb_is_a_svg: XML (optionally with a BOM) whose first kilobyte
// opens an <svg> element.
func isSVG(d []byte) bool {
	p := 0
	if len(d) >= 3 && d[0] == 0xEF && d[1] == 0xBB && d[2] == 0xBF {
		p = 3
	}

	for p < len(d) && (d[p] == ' ' || d[p] == '\t' || d[p] == '\r' || d[p] == '\n') {
		p++
	}
	if p >= len(d) || d[p] != '<' {
		return false
	}

	n := min(len(d), 1024)
	for i := p; i+4 <= n; i++ {
		if string(d[i:i+4]) == "<svg" {
			return true
		}
	}

	return false
}

func svgSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}

// svgRootTag is root_tag: the root <svg> start tag, after any prolog,
// comments and doctype.
func svgRootTag(d []byte) (from, to int, ok bool) {
	for i := 0; i+4 <= len(d); i++ {
		if d[i] != '<' {
			continue
		}
		if string(d[i:i+4]) == "<!--" {
			end := bytes.Index(d[i+4:], []byte("-->"))
			if end < 0 {
				return 0, 0, false
			}
			i += 4 + end + 2
			continue
		}
		if string(d[i:i+4]) == "<svg" && i+4 < len(d) &&
			strings.IndexByte(" \t\r\n>/", d[i+4]) >= 0 {
			return svgTagEnd(d, i)
		}
	}

	return 0, 0, false
}

func svgTagEnd(d []byte, i int) (int, int, bool) {
	var quote byte

	for k := i + 4; k < len(d); k++ {
		switch {
		case quote != 0:
			if d[k] == quote {
				quote = 0
			}
		case d[k] == '"' || d[k] == '\'':
			quote = d[k]
		case d[k] == '>':
			return i, k, true
		}
	}

	return 0, 0, false
}

// svgTagAttr locates a quoted attribute value in the root tag.
func svgTagAttr(d []byte, from, to int, name string) (at, n int, ok bool) {
	nl := len(name)
	for k := from + 4; k+nl+1 < to; k++ {
		if !svgSpace(d[k-1]) || string(d[k:k+nl]) != name {
			continue
		}

		v := k + nl
		for v < to && svgSpace(d[v]) {
			v++
		}
		if v >= to || d[v] != '=' {
			continue
		}

		v++
		for v < to && svgSpace(d[v]) {
			v++
		}
		if v >= to || (d[v] != '"' && d[v] != '\'') {
			continue
		}
		q := d[v]

		e := v + 1
		for e < to && d[e] != q {
			e++
		}

		return v + 1, e - v - 1, true
	}

	return 0, 0, false
}

// svgFloat is the prefix strtof would read: value and the rest.
func svgFloat(s string) (float32, string) {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' ||
		s[i] == '\v' || s[i] == '\f') {
		i++
	}
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := 0

	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
			digits++
		}
		if digits > 0 {
			i = j
		}
	}
	if digits == 0 {
		return 0, s
	}
	i = svgExponent(s, i)
	v, err := strconv.ParseFloat(s[:i], 32)
	if err != nil {
		return 0, s
	}

	return float32(v), s[i:]
}

func svgExponent(s string, i int) int {
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}

		k := j
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
		}
		if k > j {
			i = k
		}
	}

	return i
}

// svgUnits is attr_length's unit table (CSS px).
var svgUnits = []struct {
	name string
	px   float32
}{
	{"", 1},
	{"px", 1},
	{"pt", 96.0 / 72.0},
	{"pc", 16},
	{"in", 96},
	{"cm", 96.0 / 2.54},
	{"mm", 96.0 / 25.4},
	{"em", 16},
	{"ex", 8},
}

// svgAttrLength is attr_length: a length attribute in CSS px; false when
// missing, a percentage, or not a positive length.
func svgAttrLength(d []byte, from, to int, name string) (float32, bool) {
	at, n, ok := svgTagAttr(d, from, to, name)
	if !ok || n <= 0 || n >= 64 {
		return 0, false
	}

	v, unit := svgFloat(string(d[at : at+n]))
	for len(unit) > 0 && unit[0] == ' ' {
		unit = unit[1:]
	}

	for _, u := range svgUnits {
		if strings.HasPrefix(unit, u.name) && len(unit) == len(u.name) {
			return v * u.px, v > 0
		}
	}

	return 0, false // a percentage, or junk
}

// svgViewBox is view_box: the root's viewBox size.
func svgViewBox(d []byte, from, to int) (w, h float32, ok bool) {
	at, n, ok := svgTagAttr(d, from, to, "viewBox")
	if !ok || n >= 128 {
		return 0, 0, false
	}
	s := string(d[at : at+n])
	var v [4]float32

	for i := range 4 {
		for len(s) > 0 && (s[0] == ' ' || s[0] == ',' || s[0] == '\t' ||
			s[0] == '\n' || s[0] == '\r') {
			s = s[1:]
		}
		f, rest := svgFloat(s)
		if rest == s {
			return 0, 0, false
		}
		v[i] = f
		s = rest
	}

	return v[2], v[3], v[2] > 0 && v[3] > 0
}

// probeSVG is imb_header_svg: CSS's natural size, the vector flag.
func probeSVG(d []byte) (ImageInfo, bool) {
	from, to, ok := svgRootTag(d)
	if !ok {
		return ImageInfo{}, false
	}
	var w, h float32
	hasW, hasH := false, false
	if v, ok := svgAttrLength(d, from, to, "width"); ok {
		w, hasW = v, true
	}
	if v, ok := svgAttrLength(d, from, to, "height"); ok {
		h, hasH = v, true
	}
	vw, vh, ratio := svgViewBox(d, from, to)
	flags := ImageInfoVector

	switch {
	case hasW && !hasH:
		if ratio {
			h = w * vh / vw
		} else {
			h = 150
			flags |= ImageInfoNoHeight | ImageInfoNoRatio
		}
	case hasH && !hasW:
		if ratio {
			w = h * vw / vh
		} else {
			w = 300
			flags |= ImageInfoNoWidth | ImageInfoNoRatio
		}
	case !hasW && !hasH:
		if !ratio {
			flags |= ImageInfoNoRatio
		}
		flags |= ImageInfoNoWidth | ImageInfoNoHeight
		if ratio {
			w, h = vw, vh
		} else {
			w, h = 300, 150
		}
	}
	info := ImageInfo{
		Format: ImageSVG,
		Width:  max(1, int(math.Ceil(float64(w)))),
		Height: max(1, int(math.Ceil(float64(h)))),
		Frames: 1,
		Flags:  flags,
	}

	return info, true
}

// svgAspect is nanosvg's preserveAspectRatio: x/y alignment factors
// (0, 0.5, 1; x < 0 means "none") and meet vs slice.
func svgAspect(d []byte) (ax, ay float64, meet bool) {
	// nanosvg's default alignType is NONE: an absent preserveAspectRatio
	// stretches the viewBox into the viewport
	ax, ay, meet = -1, -1, true
	from, to, ok := svgRootTag(d)
	if !ok {
		return ax, ay, meet
	}
	at, n, ok := svgTagAttr(d, from, to, "preserveAspectRatio")
	if !ok || n <= 0 || at+n > len(d) {
		return ax, ay, meet
	}

	text := strings.TrimSpace(string(d[at : at+n]))
	for tok := range strings.FieldsSeq(text) {
		switch tok {
		case "none":
			return -1, -1, true
		case "slice":
			meet = false
		case "meet":
			meet = true
		default:
			if len(tok) < 7 {
				continue
			}

			switch tok[:4] {
			case "xMin":
				ax = 0
			case "xMid":
				ax = 0.5
			case "xMax":
				ax = 1
			}

			switch tok[4:] {
			case "YMin":
				ay = 0
			case "YMid":
				ay = 0.5
			case "YMax":
				ay = 1
			}
		}
	}

	return ax, ay, meet
}

// svgDetect is imb_is_a_svg plus a parse that really is SVG (the C only
// asks the text; a stricter signature keeps random XML out).
func svgDetect(d []byte) bool {
	if !isSVG(d) {
		return false
	}
	if _, _, ok := svgRootTag(d); !ok {
		return false
	}
	icon, err := oksvg.ReadIconStream(bytes.NewReader(d), oksvg.IgnoreErrorMode)

	return err == nil && icon != nil
}

// decodeSVG is imb_load_svg: parsed and rasterized into want_w x want_h
// (0 or less: the intrinsic size). The default preserveAspectRatio
// (xMidYMid meet) fits the viewBox inside the wanted box, centered.
func decodeSVG(d []byte, wantW, wantH int) *ImBuf {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(d), oksvg.IgnoreErrorMode)
	if err != nil || icon == nil {
		return nil
	}

	info, haveInfo := probeSVG(d)
	vbX, vbY := icon.ViewBox.X, icon.ViewBox.Y
	vbW, vbH := icon.ViewBox.W, icon.ViewBox.H
	from, to, rootOK := svgRootTag(d)
	_, _, hasViewBox := svgViewBox(d, from, to)
	if !rootOK || !hasViewBox || vbW <= 0 || vbH <= 0 {
		if !haveInfo {
			return nil
		}
		vbX, vbY = 0, 0
		vbW, vbH = svgViewport(d, from, to, info, wantW, wantH)
	}

	if wantW <= 0 || wantH <= 0 {
		if !haveInfo {
			return nil
		}
		wantW, wantH = info.Width, info.Height
	}
	wantW = clampi(wantW, 1, ImBufMaxSide)
	wantH = clampi(wantH, 1, ImBufMaxSide)
	if int64(wantW)*int64(wantH) > ImBufMaxPixels {
		return nil
	}

	ax, ay, meet := svgAspect(d)
	scale := math.Min(float64(wantW)/vbW, float64(wantH)/vbH)
	if !meet {
		scale = math.Max(float64(wantW)/vbW, float64(wantH)/vbH)
	}
	sw, sh := vbW*scale, vbH*scale
	sx, sy := (float64(wantW)-sw)*ax, (float64(wantH)-sh)*ay
	if ax < 0 { // preserveAspectRatio="none": stretch
		sw, sh = float64(wantW), float64(wantH)
		sx, sy = 0, 0
	}

	icon.ViewBox.X, icon.ViewBox.Y = vbX, vbY
	icon.ViewBox.W, icon.ViewBox.H = vbW, vbH
	icon.SetTarget(sx, sy, sw, sh)

	img := image.NewRGBA(image.Rect(0, 0, wantW, wantH))
	scanner := rasterx.NewScannerGV(wantW, wantH, img, img.Bounds())
	dasher := rasterx.NewDasher(wantW, wantH, scanner)
	icon.Draw(dasher, 1)

	return imageToImBufPremul(img) // rasterx's RGBA is already premultiplied
}

func svgViewport(d []byte, from, to int, info ImageInfo, wantW, wantH int) (vbW, vbH float64) {
	// format_svg.c: no viewBox injects the natural size when both
	// width and height exist, else the requested box
	natural := info.Flags&(ImageInfoNoWidth|ImageInfoNoHeight) == 0
	switch {
	case natural:
		vbW, vbH = float64(info.Width), float64(info.Height)
		if v, ok := svgAttrLength(d, from, to, "width"); ok {
			vbW = float64(v)
		}
		if v, ok := svgAttrLength(d, from, to, "height"); ok {
			vbH = float64(v)
		}
	case wantW > 0 && wantH > 0:
		vbW, vbH = float64(wantW), float64(wantH)
	default:
		vbW, vbH = float64(info.Width), float64(info.Height)
	}

	return vbW, vbH
}
