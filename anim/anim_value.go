//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"strconv"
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

// Fixed-width CSS color names and RGB values, sorted by name.
const namedColors = `aliceblue             f0f8ff
antiquewhite          faebd7
aqua                  00ffff
aquamarine            7fffd4
azure                 f0ffff
beige                 f5f5dc
bisque                ffe4c4
black                 000000
blanchedalmond        ffebcd
blue                  0000ff
blueviolet            8a2be2
brown                 a52a2a
burlywood             deb887
cadetblue             5f9ea0
chartreuse            7fff00
chocolate             d2691e
coral                 ff7f50
cornflowerblue        6495ed
cornsilk              fff8dc
crimson               dc143c
cyan                  00ffff
darkblue              00008b
darkcyan              008b8b
darkgoldenrod         b8860b
darkgray              a9a9a9
darkgreen             006400
darkgrey              a9a9a9
darkkhaki             bdb76b
darkmagenta           8b008b
darkolivegreen        556b2f
darkorange            ff8c00
darkorchid            9932cc
darkred               8b0000
darksalmon            e9967a
darkseagreen          8fbc8f
darkslateblue         483d8b
darkslategray         2f4f4f
darkslategrey         2f4f4f
darkturquoise         00ced1
darkviolet            9400d3
deeppink              ff1493
deepskyblue           00bfff
dimgray               696969
dimgrey               696969
dodgerblue            1e90ff
firebrick             b22222
floralwhite           fffaf0
forestgreen           228b22
fuchsia               ff00ff
gainsboro             dcdcdc
ghostwhite            f8f8ff
gold                  ffd700
goldenrod             daa520
gray                  808080
green                 008000
greenyellow           adff2f
grey                  808080
honeydew              f0fff0
hotpink               ff69b4
indianred             cd5c5c
indigo                4b0082
ivory                 fffff0
khaki                 f0e68c
lavender              e6e6fa
lavenderblush         fff0f5
lawngreen             7cfc00
lemonchiffon          fffacd
lightblue             add8e6
lightcoral            f08080
lightcyan             e0ffff
lightgoldenrodyellow  fafad2
lightgray             d3d3d3
lightgreen            90ee90
lightgrey             d3d3d3
lightpink             ffb6c1
lightsalmon           ffa07a
lightseagreen         20b2aa
lightskyblue          87cefa
lightslategray        778899
lightslategrey        778899
lightsteelblue        b0c4de
lightyellow           ffffe0
lime                  00ff00
limegreen             32cd32
linen                 faf0e6
magenta               ff00ff
maroon                800000
mediumaquamarine      66cdaa
mediumblue            0000cd
mediumorchid          ba55d3
mediumpurple          9370db
mediumseagreen        3cb371
mediumslateblue       7b68ee
mediumspringgreen     00fa9a
mediumturquoise       48d1cc
mediumvioletred       c71585
midnightblue          191970
mintcream             f5fffa
mistyrose             ffe4e1
moccasin              ffe4b5
navajowhite           ffdead
navy                  000080
oldlace               fdf5e6
olive                 808000
olivedrab             6b8e23
orange                ffa500
orangered             ff4500
orchid                da70d6
palegoldenrod         eee8aa
palegreen             98fb98
paleturquoise         afeeee
palevioletred         db7093
papayawhip            ffefd5
peachpuff             ffdab9
peru                  cd853f
pink                  ffc0cb
plum                  dda0dd
powderblue            b0e0e6
purple                800080
rebeccapurple         663399
red                   ff0000
rosybrown             bc8f8f
royalblue             4169e1
saddlebrown           8b4513
salmon                fa8072
sandybrown            f4a460
seagreen              2e8b57
seashell              fff5ee
sienna                a0522d
silver                c0c0c0
skyblue               87ceeb
slateblue             6a5acd
slategray             708090
slategrey             708090
snow                  fffafa
springgreen           00ff7f
steelblue             4682b4
tan                   d2b48c
teal                  008080
thistle               d8bfd8
tomato                ff6347
turquoise             40e0d0
violet                ee82ee
wheat                 f5deb3
white                 ffffff
whitesmoke            f5f5f5
yellow                ffff00
yellowgreen           9acd32
`

func namedRGB(name string) (uint32, bool) {
	if len(name) < 3 || len(name) > 20 || name[len(name)-1] == ' ' {
		return 0, false
	}

	const width = 29

	// First row for each initial, followed by the end of the table.
	starts := [...]uint8{
		0, 5, 13, 21, 45, 45, 49, 57, 59, 62, 62, 63, 85, 100,
		102, 108, 119, 119, 123, 137, 142, 142, 143, 146, 146, 148, 148,
	}

	initial := int(name[0] - 'a')
	if initial >= len(starts)-1 {
		return 0, false
	}

	rows := starts[initial:]
	for i := rows[0]; i < rows[1]; i++ {
		row := namedColors[int(i)*width : (int(i)+1)*width]
		if row[len(name)] != ' ' || row[:len(name)] != name {
			continue
		}

		rgb, _ := strconv.ParseUint(row[22:28], 16, 24)

		return uint32(rgb), true
	}

	return 0, false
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

	if rgb, ok := namedRGB(low); ok {
		rgba[0] = float32((rgb>>16)&255) / 255
		rgba[1] = float32((rgb>>8)&255) / 255
		rgba[2] = float32(rgb&255) / 255
		rgba[3] = 1

		return rgba, true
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
