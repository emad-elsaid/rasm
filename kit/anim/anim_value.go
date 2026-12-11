//go:build !noanim

// Property ids and values as text ("100px", "#f80", "rgb(...)", "+=50") (port of anim/value.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"strings"

	"github.com/emad-elsaid/bui-go/core"
)

// Units (BK_UNIT_*).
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

// Fixed property ids (BK_PROP_*).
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

var fixedProps = [...]string{
	"", "x", "y", "z", "scale", "scaleX", "scaleY", "rotate",
	"rotateX", "rotateY", "skewX", "skewY", "opacity", "width", "height", "color",
	"backgroundColor", "value",
}

var propAliases = []struct {
	alias string
	prop  int
}{
	{"rotation", PropRotate}, {"rotationx", PropRotateX}, {"rotationy", PropRotateY},
	{"rotatez", PropRotate}, {"rotationz", PropRotate}, {"translatex", PropX},
	{"translatey", PropY}, {"translatez", PropZ}, {"autoalpha", PropOpacity},
	{"alpha", PropOpacity}, {"bg", PropBackgroundColor}, {"background", PropBackgroundColor},
	{"textcolor", PropColor},
}

var valueState struct {
	names []string // interned, by id - PropFixed
	keys  []string // their normalized spellings
}

// normalize is lowercase, without '-' and '_'.
func normalizeProp(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '-' && s[i] != '_' {
			b.WriteByte(asciiLower(s[i]))
		}
	}
	return b.String()
}

// camelProp is "scale-x" / "scale_x" as camelCase: the name properties are known by.
func camelProp(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	up := false
	for i := 0; i < len(s); i++ {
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

// AnimProp is BK_anim_prop: a property's id by name.
func AnimProp(name string) int {
	if name == "" {
		return 0
	}
	key := normalizeProp(name)
	for i := 1; i < PropFixed; i++ {
		if key == normalizeProp(fixedProps[i]) {
			return i
		}
	}
	for i := range propAliases {
		if key == propAliases[i].alias {
			return propAliases[i].prop
		}
	}
	for i := range valueState.names {
		if key == valueState.keys[i] {
			return PropFixed + i
		}
	}
	valueState.names = append(valueState.names, camelProp(name))
	valueState.keys = append(valueState.keys, key)
	return PropFixed + len(valueState.names) - 1
}

// AnimPropName is BK_anim_prop_name.
func AnimPropName(prop int) string {
	if prop > 0 && prop < PropFixed {
		return fixedProps[prop]
	}
	i := prop - PropFixed
	if i >= 0 && i < len(valueState.names) {
		return valueState.names[i]
	}
	return ""
}

func valueExit() {
	valueState.names = nil
	valueState.keys = nil
}

// Colors (CSS: hex, rgb(), hsl(), names).

// The CSS named colors, as 0xRRGGBB.
var namedColors = []struct {
	name string
	rgb  uint32
}{
	{"aliceblue", 0xf0f8ff}, {"antiquewhite", 0xfaebd7}, {"aqua", 0x00ffff}, {"aquamarine", 0x7fffd4},
	{"azure", 0xf0ffff}, {"beige", 0xf5f5dc}, {"bisque", 0xffe4c4}, {"black", 0x000000},
	{"blanchedalmond", 0xffebcd}, {"blue", 0x0000ff}, {"blueviolet", 0x8a2be2}, {"brown", 0xa52a2a},
	{"burlywood", 0xdeb887}, {"cadetblue", 0x5f9ea0}, {"chartreuse", 0x7fff00}, {"chocolate", 0xd2691e},
	{"coral", 0xff7f50}, {"cornflowerblue", 0x6495ed}, {"cornsilk", 0xfff8dc}, {"crimson", 0xdc143c},
	{"cyan", 0x00ffff}, {"darkblue", 0x00008b}, {"darkcyan", 0x008b8b}, {"darkgoldenrod", 0xb8860b},
	{"darkgray", 0xa9a9a9}, {"darkgreen", 0x006400}, {"darkgrey", 0xa9a9a9}, {"darkkhaki", 0xbdb76b},
	{"darkmagenta", 0x8b008b}, {"darkolivegreen", 0x556b2f}, {"darkorange", 0xff8c00},
	{"darkorchid", 0x9932cc}, {"darkred", 0x8b0000}, {"darksalmon", 0xe9967a}, {"darkseagreen", 0x8fbc8f},
	{"darkslateblue", 0x483d8b}, {"darkslategray", 0x2f4f4f}, {"darkslategrey", 0x2f4f4f},
	{"darkturquoise", 0x00ced1}, {"darkviolet", 0x9400d3}, {"deeppink", 0xff1493},
	{"deepskyblue", 0x00bfff}, {"dimgray", 0x696969}, {"dimgrey", 0x696969}, {"dodgerblue", 0x1e90ff},
	{"firebrick", 0xb22222}, {"floralwhite", 0xfffaf0}, {"forestgreen", 0x228b22}, {"fuchsia", 0xff00ff},
	{"gainsboro", 0xdcdcdc}, {"ghostwhite", 0xf8f8ff}, {"gold", 0xffd700}, {"goldenrod", 0xdaa520},
	{"gray", 0x808080}, {"green", 0x008000}, {"greenyellow", 0xadff2f}, {"grey", 0x808080},
	{"honeydew", 0xf0fff0}, {"hotpink", 0xff69b4}, {"indianred", 0xcd5c5c}, {"indigo", 0x4b0082},
	{"ivory", 0xfffff0}, {"khaki", 0xf0e68c}, {"lavender", 0xe6e6fa}, {"lavenderblush", 0xfff0f5},
	{"lawngreen", 0x7cfc00}, {"lemonchiffon", 0xfffacd}, {"lightblue", 0xadd8e6}, {"lightcoral", 0xf08080},
	{"lightcyan", 0xe0ffff}, {"lightgoldenrodyellow", 0xfafad2}, {"lightgray", 0xd3d3d3},
	{"lightgreen", 0x90ee90}, {"lightgrey", 0xd3d3d3}, {"lightpink", 0xffb6c1}, {"lightsalmon", 0xffa07a},
	{"lightseagreen", 0x20b2aa}, {"lightskyblue", 0x87cefa}, {"lightslategray", 0x778899},
	{"lightslategrey", 0x778899}, {"lightsteelblue", 0xb0c4de}, {"lightyellow", 0xffffe0},
	{"lime", 0x00ff00}, {"limegreen", 0x32cd32}, {"linen", 0xfaf0e6}, {"magenta", 0xff00ff},
	{"maroon", 0x800000}, {"mediumaquamarine", 0x66cdaa}, {"mediumblue", 0x0000cd},
	{"mediumorchid", 0xba55d3}, {"mediumpurple", 0x9370db}, {"mediumseagreen", 0x3cb371},
	{"mediumslateblue", 0x7b68ee}, {"mediumspringgreen", 0x00fa9a}, {"mediumturquoise", 0x48d1cc},
	{"mediumvioletred", 0xc71585}, {"midnightblue", 0x191970}, {"mintcream", 0xf5fffa},
	{"mistyrose", 0xffe4e1}, {"moccasin", 0xffe4b5}, {"navajowhite", 0xffdead}, {"navy", 0x000080},
	{"oldlace", 0xfdf5e6}, {"olive", 0x808000}, {"olivedrab", 0x6b8e23}, {"orange", 0xffa500},
	{"orangered", 0xff4500}, {"orchid", 0xda70d6}, {"palegoldenrod", 0xeee8aa}, {"palegreen", 0x98fb98},
	{"paleturquoise", 0xafeeee}, {"palevioletred", 0xdb7093}, {"papayawhip", 0xffefd5},
	{"peachpuff", 0xffdab9}, {"peru", 0xcd853f}, {"pink", 0xffc0cb}, {"plum", 0xdda0dd},
	{"powderblue", 0xb0e0e6}, {"purple", 0x800080}, {"rebeccapurple", 0x663399}, {"red", 0xff0000},
	{"rosybrown", 0xbc8f8f}, {"royalblue", 0x4169e1}, {"saddlebrown", 0x8b4513}, {"salmon", 0xfa8072},
	{"sandybrown", 0xf4a460}, {"seagreen", 0x2e8b57}, {"seashell", 0xfff5ee}, {"sienna", 0xa0522d},
	{"silver", 0xc0c0c0}, {"skyblue", 0x87ceeb}, {"slateblue", 0x6a5acd}, {"slategray", 0x708090},
	{"slategrey", 0x708090}, {"snow", 0xfffafa}, {"springgreen", 0x00ff7f}, {"steelblue", 0x4682b4},
	{"tan", 0xd2b48c}, {"teal", 0x008080}, {"thistle", 0xd8bfd8}, {"tomato", 0xff6347},
	{"turquoise", 0x40e0d0}, {"violet", 0xee82ee}, {"wheat", 0xf5deb3}, {"white", 0xffffff},
	{"whitesmoke", 0xf5f5f5}, {"yellow", 0xffff00}, {"yellowgreen", 0x9acd32},
}

func hexval(c byte) int {
	if c >= '0' && c <= '9' {
		return int(c - '0')
	}
	c = asciiLower(c)
	if c >= 'a' && c <= 'f' {
		return int(c-'a') + 10
	}
	return -1
}

func parseHex(s string, rgba *[4]float32) bool {
	n := len(s)
	if n != 3 && n != 4 && n != 6 && n != 8 {
		return false
	}
	var d [8]int
	for i := 0; i < n; i++ {
		d[i] = hexval(s[i])
		if d[i] < 0 {
			return false
		}
	}
	short := n <= 4
	for c := 0; c < 4; c++ {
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
	return true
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

// parseFunc parses rgb()/rgba()/hsl()/hsla().
func parseFunc(s string, rgba *[4]float32) bool {
	hsl := strings.HasPrefix(s, "hsl")
	if !hsl && !strings.HasPrefix(s, "rgb") {
		return false
	}
	idx := strings.IndexByte(s, '(')
	if idx < 0 {
		return false
	}
	p := idx + 1
	v := [4]float64{0, 0, 0, 1}
	var pct [4]bool
	n := 0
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
	if n < 3 {
		return false
	}
	if n == 4 {
		if pct[3] {
			rgba[3] = float32(v[3] / 100.0)
		} else {
			rgba[3] = float32(v[3])
		}
	} else {
		rgba[3] = 1.0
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
		for c := 0; c < 3; c++ {
			if pct[c] {
				rgba[c] = float32(v[c] / 100.0)
			} else {
				rgba[c] = float32(v[c] / 255.0)
			}
		}
	}
	for c := 0; c < 4; c++ {
		rgba[c] = clampF(rgba[c], 0.0, 1.0)
	}
	return true
}

func parseColor(s string, rgba *[4]float32) bool {
	if len(s) > 0 && s[0] == '#' {
		return parseHex(s[1:], rgba)
	}
	low := s
	if len(low) > 31 {
		low = low[:31]
	}
	low = strings.ToLower(low)
	if parseFunc(low, rgba) {
		return true
	}
	if low == "transparent" {
		rgba[0], rgba[1], rgba[2], rgba[3] = 0, 0, 0, 0
		return true
	}
	for i := range namedColors {
		if low == namedColors[i].name {
			rgba[0] = float32((namedColors[i].rgb>>16)&255) / 255.0
			rgba[1] = float32((namedColors[i].rgb>>8)&255) / 255.0
			rgba[2] = float32(namedColors[i].rgb&255) / 255.0
			rgba[3] = 1.0
			return true
		}
	}
	return false
}

var valueUnits = []struct {
	suffix string
	unit   int
}{
	{"px", UnitPx}, {"%", UnitPercent}, {"rem", UnitRem}, {"em", UnitEm},
	{"vw", UnitVw}, {"vh", UnitVh}, {"deg", UnitDeg}, {"rad", UnitRad},
	{"turn", UnitTurn},
}

// AnimParseValue is BK_anim_parse_value: 1 number, 4 for a color, or 0 when it isn't a value.
func AnimParseValue(text string, rValue *[4]float32, rUnit, rRel *int) int {
	*rUnit = UnitNone
	*rRel = 0
	text = strings.TrimLeft(text, " ")
	if len(text) >= 2 && (text[0] == '+' || text[0] == '-') && text[1] == '=' {
		if text[0] == '+' {
			*rRel = 1
		} else {
			*rRel = -1
		}
		text = text[2:]
	}
	f, rest, ok := scanFloatPrefix(text)
	if ok && !isFinite64(f) {
		return 0 // "nan", "inf", "1e999": not a value
	}
	if !ok {
		if *rRel == 0 && parseColor(text, rValue) {
			*rUnit = UnitColor
			return 4
		}
		return 0
	}
	rest = strings.TrimLeft(rest, " ")
	unit := UnitNone
	for i := range valueUnits {
		if core.StrCasecmp(rest, valueUnits[i].suffix) == 0 {
			unit = valueUnits[i].unit
			break
		}
	}
	if rest != "" && unit == UnitNone {
		return 0 // "12abc"
	}
	rValue[0] = float32(f)
	*rUnit = unit
	return 1
}
