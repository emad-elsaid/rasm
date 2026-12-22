//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"strings"
)

// Units.
const (
	UnitNone = iota
	UnitPx
	UnitPercent
	UnitEm
	UnitRem
	UnitVw
	UnitVh
	UnitDeg
	UnitRad
	UnitTurn
	UnitColor
)

// Fixed property ids.
const (
	PropX = 1 + iota
	PropY
	PropZ
	PropScale
	PropScaleX
	PropScaleY
	PropRotate
	PropRotateX
	PropRotateY
	PropSkewX
	PropSkewY
	PropOpacity
	PropWidth
	PropHeight
	PropColor
	PropBackgroundColor
	PropValue
	PropFixed // the first interned id
)

func fixedProp(key string) int {
	switch key {
	case "x", "translatex":
		return PropX
	case "y", "translatey":
		return PropY
	case "z", "translatez":
		return PropZ
	case "scale":
		return PropScale
	case "scalex":
		return PropScaleX
	case "scaley":
		return PropScaleY
	case "rotate", "rotation", "rotatez", "rotationz":
		return PropRotate
	case "rotatex", "rotationx":
		return PropRotateX
	case "rotatey", "rotationy":
		return PropRotateY
	case "skewx":
		return PropSkewX
	case "skewy":
		return PropSkewY
	case "opacity", "autoalpha", "alpha":
		return PropOpacity
	case "width":
		return PropWidth
	case "height":
		return PropHeight
	case "color", "textcolor":
		return PropColor
	case "backgroundcolor", "bg", "background":
		return PropBackgroundColor
	case "value":
		return PropValue
	}

	return 0
}

func fixedPropName(prop int) string {
	switch prop {
	case PropX:
		return "x"
	case PropY:
		return "y"
	case PropZ:
		return "z"
	case PropScale:
		return "scale"
	case PropScaleX:
		return "scaleX"
	case PropScaleY:
		return "scaleY"
	case PropRotate:
		return "rotate"
	case PropRotateX:
		return "rotateX"
	case PropRotateY:
		return "rotateY"
	case PropSkewX:
		return "skewX"
	case PropSkewY:
		return "skewY"
	case PropOpacity:
		return "opacity"
	case PropWidth:
		return "width"
	case PropHeight:
		return "height"
	case PropColor:
		return "color"
	case PropBackgroundColor:
		return "backgroundColor"
	case PropValue:
		return "value"
	}

	return ""
}

// Properties assigns stable custom IDs to names for a group of animation targets.
type Properties struct {
	names []string // interned, by id - PropFixed
	keys  []string // their normalized spellings
}

// normalize is lowercase, without '-' and '_'.
func normalizeProp(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "-", "")

	return strings.ReplaceAll(s, "_", "")
}

// camelProp converts hyphenated and underscored property names to camel case.
func camelProp(s string) string {
	var b strings.Builder

	b.Grow(len(s))

	up := false

	for i := range len(s) {
		if s[i] == '-' || s[i] == '_' {
			up = b.Len() > 0

			continue
		}

		c := s[i]
		if up && c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}

		b.WriteByte(c)

		up = false
	}

	return b.String()
}

// Prop returns the property ID, registering unknown names and returning zero for an empty name.
func (p *Properties) Prop(name string) int {
	if name == "" {
		return 0
	}

	key := normalizeProp(name)
	if prop := fixedProp(key); prop != 0 {
		return prop
	}

	for i := range p.names {
		if key == p.keys[i] {
			return PropFixed + i
		}
	}

	p.names = append(p.names, camelProp(name))
	p.keys = append(p.keys, key)

	return PropFixed + len(p.names) - 1
}

// PropName returns the canonical property name or an empty string for an unknown ID.
func (p *Properties) PropName(prop int) string {
	if prop > 0 && prop < PropFixed {
		return fixedPropName(prop)
	}

	i := prop - PropFixed
	if i >= 0 && i < len(p.names) {
		return p.names[i]
	}

	return ""
}

// Colors (CSS: hex, rgb(), hsl(), names).

// shared: CSS color names have fixed 0xRRGGBB values across themes.
var namedColors = [...]struct {
	name string
	rgb  uint32
}{
	{"aliceblue", 0xf0f8ff},
	{"antiquewhite", 0xfaebd7},
	{"aqua", 0x00ffff},
	{"aquamarine", 0x7fffd4},
	{"azure", 0xf0ffff},
	{"beige", 0xf5f5dc},
	{"bisque", 0xffe4c4},
	{"black", 0x000000},
	{"blanchedalmond", 0xffebcd},
	{"blue", 0x0000ff},
	{"blueviolet", 0x8a2be2},
	{"brown", 0xa52a2a},
	{"burlywood", 0xdeb887},
	{"cadetblue", 0x5f9ea0},
	{"chartreuse", 0x7fff00},
	{"chocolate", 0xd2691e},
	{"coral", 0xff7f50},
	{"cornflowerblue", 0x6495ed},
	{"cornsilk", 0xfff8dc},
	{"crimson", 0xdc143c},
	{"cyan", 0x00ffff},
	{"darkblue", 0x00008b},
	{"darkcyan", 0x008b8b},
	{"darkgoldenrod", 0xb8860b},
	{"darkgray", 0xa9a9a9},
	{"darkgreen", 0x006400},
	{"darkgrey", 0xa9a9a9},
	{"darkkhaki", 0xbdb76b},
	{"darkmagenta", 0x8b008b},
	{"darkolivegreen", 0x556b2f},
	{"darkorange", 0xff8c00},
	{"darkorchid", 0x9932cc},
	{"darkred", 0x8b0000},
	{"darksalmon", 0xe9967a},
	{"darkseagreen", 0x8fbc8f},
	{"darkslateblue", 0x483d8b},
	{"darkslategray", 0x2f4f4f},
	{"darkslategrey", 0x2f4f4f},
	{"darkturquoise", 0x00ced1},
	{"darkviolet", 0x9400d3},
	{"deeppink", 0xff1493},
	{"deepskyblue", 0x00bfff},
	{"dimgray", 0x696969},
	{"dimgrey", 0x696969},
	{"dodgerblue", 0x1e90ff},
	{"firebrick", 0xb22222},
	{"floralwhite", 0xfffaf0},
	{"forestgreen", 0x228b22},
	{"fuchsia", 0xff00ff},
	{"gainsboro", 0xdcdcdc},
	{"ghostwhite", 0xf8f8ff},
	{"gold", 0xffd700},
	{"goldenrod", 0xdaa520},
	{"gray", 0x808080},
	{"green", 0x008000},
	{"greenyellow", 0xadff2f},
	{"grey", 0x808080},
	{"honeydew", 0xf0fff0},
	{"hotpink", 0xff69b4},
	{"indianred", 0xcd5c5c},
	{"indigo", 0x4b0082},
	{"ivory", 0xfffff0},
	{"khaki", 0xf0e68c},
	{"lavender", 0xe6e6fa},
	{"lavenderblush", 0xfff0f5},
	{"lawngreen", 0x7cfc00},
	{"lemonchiffon", 0xfffacd},
	{"lightblue", 0xadd8e6},
	{"lightcoral", 0xf08080},
	{"lightcyan", 0xe0ffff},
	{"lightgoldenrodyellow", 0xfafad2},
	{"lightgray", 0xd3d3d3},
	{"lightgreen", 0x90ee90},
	{"lightgrey", 0xd3d3d3},
	{"lightpink", 0xffb6c1},
	{"lightsalmon", 0xffa07a},
	{"lightseagreen", 0x20b2aa},
	{"lightskyblue", 0x87cefa},
	{"lightslategray", 0x778899},
	{"lightslategrey", 0x778899},
	{"lightsteelblue", 0xb0c4de},
	{"lightyellow", 0xffffe0},
	{"lime", 0x00ff00},
	{"limegreen", 0x32cd32},
	{"linen", 0xfaf0e6},
	{"magenta", 0xff00ff},
	{"maroon", 0x800000},
	{"mediumaquamarine", 0x66cdaa},
	{"mediumblue", 0x0000cd},
	{"mediumorchid", 0xba55d3},
	{"mediumpurple", 0x9370db},
	{"mediumseagreen", 0x3cb371},
	{"mediumslateblue", 0x7b68ee},
	{"mediumspringgreen", 0x00fa9a},
	{"mediumturquoise", 0x48d1cc},
	{"mediumvioletred", 0xc71585},
	{"midnightblue", 0x191970},
	{"mintcream", 0xf5fffa},
	{"mistyrose", 0xffe4e1},
	{"moccasin", 0xffe4b5},
	{"navajowhite", 0xffdead},
	{"navy", 0x000080},
	{"oldlace", 0xfdf5e6},
	{"olive", 0x808000},
	{"olivedrab", 0x6b8e23},
	{"orange", 0xffa500},
	{"orangered", 0xff4500},
	{"orchid", 0xda70d6},
	{"palegoldenrod", 0xeee8aa},
	{"palegreen", 0x98fb98},
	{"paleturquoise", 0xafeeee},
	{"palevioletred", 0xdb7093},
	{"papayawhip", 0xffefd5},
	{"peachpuff", 0xffdab9},
	{"peru", 0xcd853f},
	{"pink", 0xffc0cb},
	{"plum", 0xdda0dd},
	{"powderblue", 0xb0e0e6},
	{"purple", 0x800080},
	{"rebeccapurple", 0x663399},
	{"red", 0xff0000},
	{"rosybrown", 0xbc8f8f},
	{"royalblue", 0x4169e1},
	{"saddlebrown", 0x8b4513},
	{"salmon", 0xfa8072},
	{"sandybrown", 0xf4a460},
	{"seagreen", 0x2e8b57},
	{"seashell", 0xfff5ee},
	{"sienna", 0xa0522d},
	{"silver", 0xc0c0c0},
	{"skyblue", 0x87ceeb},
	{"slateblue", 0x6a5acd},
	{"slategray", 0x708090},
	{"slategrey", 0x708090},
	{"snow", 0xfffafa},
	{"springgreen", 0x00ff7f},
	{"steelblue", 0x4682b4},
	{"tan", 0xd2b48c},
	{"teal", 0x008080},
	{"thistle", 0xd8bfd8},
	{"tomato", 0xff6347},
	{"turquoise", 0x40e0d0},
	{"violet", 0xee82ee},
	{"wheat", 0xf5deb3},
	{"white", 0xffffff},
	{"whitesmoke", 0xf5f5f5},
	{"yellow", 0xffff00},
	{"yellowgreen", 0x9acd32},
}

func hexval(c byte) int {
	if c >= '0' && c <= '9' {
		return int(c - '0')
	}

	if c >= 'A' && c <= 'Z' {
		c += 'a' - 'A'
	}

	if c >= 'a' && c <= 'f' {
		return int(c-'a') + 10
	}

	return -1
}

func parseHex(s string) (rgba [4]float32, ok bool) {
	n := len(s)
	if n != 3 && n != 4 && n != 6 && n != 8 {
		return rgba, false
	}

	var d [8]int

	for i := range n {
		d[i] = hexval(s[i])
		if d[i] < 0 {
			return rgba, false
		}
	}

	short := n <= 4

	for c := range 4 {
		idx := 2 * c
		if short {
			idx = c
		}

		if idx >= n {
			rgba[c] = 1.0

			continue
		}

		var v int

		if short {
			v = d[c] * 17
		} else {
			v = d[2*c]*16 + d[2*c+1]
		}

		rgba[c] = float32(v) / 255.0
	}

	return rgba, true
}

func hueRGB(p, q, t float32) float32 {
	if t < 0.0 {
		t += 1.0
	} else if t > 1.0 {
		t -= 1.0
	}

	if t < 1.0/6 {
		return p + (q-p)*6.0*t
	}

	if t < 0.5 {
		return q
	}

	if t < 2.0/3 {
		return p + (q-p)*(2.0/3-t)*6.0
	}

	return p
}

func colorChannels(s string) (v [4]float64, pct [4]bool, n int) {
	v[3] = 1

	p := 0
	for p < len(s) && s[p] != ')' && n < 4 {
		for p < len(s) && (s[p] == ' ' || s[p] == ',' || s[p] == '/') {
			p++
		}

		f, rest, ok := scanFloatPrefix(s[p:])
		if !ok || !isFinite64(f) {
			break
		}

		p = len(s) - len(rest)
		pct[n] = strings.HasPrefix(rest, "%")

		if pct[n] {
			p++
		}

		v[n] = f
		n++

		for p < len(s) && ((s[p] >= 'a' && s[p] <= 'z') || (s[p] >= 'A' && s[p] <= 'Z')) {
			p++ // "deg" after a hue
		}
	}

	return v, pct, n
}

// parseFunc parses rgb()/rgba()/hsl()/hsla().
func parseFunc(s string) (rgba [4]float32, ok bool) {
	hsl := strings.HasPrefix(s, "hsl")
	if !hsl && !strings.HasPrefix(s, "rgb") {
		return rgba, false
	}

	_, after, ok := strings.Cut(s, "(")
	if !ok {
		return rgba, false
	}

	v, pct, n := colorChannels(after)
	if n < 3 {
		return rgba, false
	}

	rgba[3] = float32(v[3])
	if pct[3] {
		rgba[3] = float32(v[3] / 100)
	}

	if hsl {
		h := float32(math.Mod(v[0], 360.0) / 360.0)
		sat := float32(v[1] / 100.0)
		l := float32(v[2] / 100.0)
		q := l * (1.0 + sat)

		if l >= 0.5 {
			q = l + sat - l*sat
		}

		pp := 2.0*l - q

		rgba[0] = hueRGB(pp, q, h+1.0/3)
		rgba[1] = hueRGB(pp, q, h)
		rgba[2] = hueRGB(pp, q, h-1.0/3)
	} else {
		for c := range 3 {
			scale := 255.0
			if pct[c] {
				scale = 100
			}

			rgba[c] = float32(v[c] / scale)
		}
	}

	for c := range 4 {
		rgba[c] = clampF(rgba[c], 0.0, 1.0)
	}

	return rgba, true
}

func parseColor(s string) (rgba [4]float32, ok bool) {
	if len(s) > 0 && s[0] == '#' {
		return parseHex(s[1:])
	}

	low := strings.ToLower(s)
	if rgba, ok := parseFunc(low); ok {
		return rgba, true
	}

	if low == "transparent" {
		return rgba, true
	}

	for i := range namedColors {
		if low == namedColors[i].name {
			rgba[0] = float32((namedColors[i].rgb>>16)&255) / 255.0
			rgba[1] = float32((namedColors[i].rgb>>8)&255) / 255.0
			rgba[2] = float32(namedColors[i].rgb&255) / 255.0
			rgba[3] = 1.0

			return rgba, true
		}
	}

	return rgba, false
}

func scalarUnit(s string) int {
	switch {
	case strings.EqualFold(s, "px"):
		return UnitPx
	case strings.EqualFold(s, "%"):
		return UnitPercent
	case strings.EqualFold(s, "rem"):
		return UnitRem
	case strings.EqualFold(s, "em"):
		return UnitEm
	case strings.EqualFold(s, "vw"):
		return UnitVw
	case strings.EqualFold(s, "vh"):
		return UnitVh
	case strings.EqualFold(s, "deg"):
		return UnitDeg
	case strings.EqualFold(s, "rad"):
		return UnitRad
	case strings.EqualFold(s, "turn"):
		return UnitTurn
	}

	return UnitNone
}

// ParseValue returns a scalar in value[0] or RGBA for UnitColor, plus the relative sign.
func ParseValue(text string) (value [4]float32, unit, relative int, ok bool) {
	unit = UnitNone
	text = strings.TrimLeft(text, " ")

	if len(text) >= 2 && (text[0] == '+' || text[0] == '-') && text[1] == '=' {
		if text[0] == '+' {
			relative = 1
		} else {
			relative = -1
		}

		text = text[2:]
	}

	f, rest, ok := scanFloatPrefix(text)
	if ok && !isFinite64(f) {
		return value, unit, relative, false // "nan", "inf", "1e999": not a value
	}

	if !ok {
		if relative == 0 {
			if color, ok := parseColor(text); ok {
				return color, UnitColor, relative, true
			}
		}

		return value, unit, relative, false
	}

	rest = strings.TrimLeft(rest, " ")
	unit = scalarUnit(rest)

	if rest != "" && unit == UnitNone {
		return value, unit, relative, false // "12abc"
	}

	value[0] = float32(f)

	return value, unit, relative, true
}
