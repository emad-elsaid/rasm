// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"math"

	"github.com/go-text/typesetting/font/opentype/tables"
)

type pixelOp func(uint32, uint32) uint32

func compositeOp(mode tables.CompositeMode, src, dst bool) (pixelOp, bool) {
	union := src || dst

	switch mode {
	case tables.CompositeClear:
		return func(_, _ uint32) uint32 { return 0 }, false
	case tables.CompositeSrc:
		return func(s, _ uint32) uint32 { return s }, src
	case tables.CompositeDest:
		return func(_, d uint32) uint32 { return d }, dst
	case tables.CompositeSrcOver:
		return over, union
	case tables.CompositeDestOver:
		return func(s, d uint32) uint32 { return over(d, s) }, union
	case tables.CompositeSrcIn:
		return func(s, d uint32) uint32 { return fade(s, d>>24) }, src && dst
	case tables.CompositeDestIn:
		return func(s, d uint32) uint32 { return fade(d, s>>24) }, src && dst
	case tables.CompositeSrcOut:
		return func(s, d uint32) uint32 { return fade(s, 255-d>>24) }, src
	case tables.CompositeDestOut:
		return func(s, d uint32) uint32 { return fade(d, 255-s>>24) }, dst
	case tables.CompositeSrcAtop:
		return atop, dst
	case tables.CompositeDestAtop:
		return func(s, d uint32) uint32 { return atop(d, s) }, src
	case tables.CompositeXor:
		return func(s, d uint32) uint32 {
			return mixLight(s, d, float64(s>>24)*float64(255-d>>24)/255, float64(d>>24)*float64(255-s>>24)/255)
		}, union
	case tables.CompositePlus:
		return plus, union
	case tables.CompositeScreen, tables.CompositeOverlay, tables.CompositeDarken, tables.CompositeLighten,
		tables.CompositeColorDodge, tables.CompositeColorBurn, tables.CompositeHardLight, tables.CompositeSoftLight,
		tables.CompositeDifference, tables.CompositeExclusion, tables.CompositeMultiply, tables.CompositeHslHue,
		tables.CompositeHslSaturation, tables.CompositeHslColor, tables.CompositeHslLuminosity:
		return func(s, d uint32) uint32 { return blendPixel(mode, s, d) }, union
	}

	return nil, false
}

func atop(s, d uint32) uint32 {
	alpha := float64(d >> 24)
	weight := alpha * float64(s>>24) / 255

	return mixLight(s, d, weight, alpha-weight)
}

func plus(s, d uint32) uint32 {
	return mixLight(s, d, float64(s>>24), float64(d>>24))
}

func linearRGB(c uint32) [3]float64 {
	var rgb [3]float64

	a := float64(c >> 24)

	if a == 0 {
		return rgb
	}

	for i := range rgb {
		v := float64(c>>(16-8*i)&255) / a
		if v <= 0.04045 {
			rgb[i] = v / 12.92
		} else {
			rgb[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}

	return rgb
}

func encodeLight(rgb [3]float64, alpha float64) uint32 {
	if alpha <= 0 {
		return 0
	}

	out := uint32(alpha+0.5) << 24
	for i, v := range rgb {
		v = max(0, min(1, v/alpha))
		if v <= 0.0031308 {
			v *= 12.92
		} else if v < 1 {
			v = 1.055*math.Pow(v, 1/2.4) - 0.055
		}

		out |= uint32(v*alpha+0.5) << (16 - 8*i)
	}

	return out
}

func mixLight(s, d uint32, sw, dw float64) uint32 {
	a, b := linearRGB(s), linearRGB(d)
	for i := range a {
		a[i] = a[i]*sw + b[i]*dw
	}

	return encodeLight(a, min(255, sw+dw))
}

func blendPixel(mode tables.CompositeMode, src, dst uint32) uint32 {
	if src>>24 == 0 || dst>>24 == 0 {
		return src + dst
	}

	sa, da := float64(src>>24), float64(dst>>24)

	s, d := linearRGB(src), linearRGB(dst)
	b := blendRGB(mode, s, d)

	for i, v := range b {
		b[i] = (s[i]*sa*(255-da) + d[i]*da*(255-sa) + v*sa*da) / 255
	}

	return encodeLight(b, sa+da-sa*da/255)
}

func blendRGB(mode tables.CompositeMode, s, d [3]float64) [3]float64 {
	switch mode {
	case tables.CompositeHslHue:
		return setLum(setSat(s, saturation(d)), lum(d))
	case tables.CompositeHslSaturation:
		return setLum(setSat(d, saturation(s)), lum(d))
	case tables.CompositeHslColor:
		return setLum(s, lum(d))
	case tables.CompositeHslLuminosity:
		return setLum(d, lum(s))
	case tables.CompositeScreen:
		return channels(s, d, func(a, b float64) float64 { return a + b - a*b })
	case tables.CompositeOverlay:
		return channels(d, s, hardLight)
	case tables.CompositeDarken:
		return channels(s, d, math.Min)
	case tables.CompositeLighten:
		return channels(s, d, math.Max)
	case tables.CompositeColorDodge:
		return channels(s, d, dodge)
	case tables.CompositeColorBurn:
		return channels(s, d, func(a, b float64) float64 { return 1 - dodge(1-a, 1-b) })
	case tables.CompositeHardLight:
		return channels(s, d, hardLight)
	case tables.CompositeSoftLight:
		return channels(s, d, softLight)
	case tables.CompositeDifference:
		return channels(s, d, func(a, b float64) float64 { return math.Abs(a - b) })
	case tables.CompositeExclusion:
		return channels(s, d, func(a, b float64) float64 { return a + b - 2*a*b })
	case tables.CompositeMultiply:
		return channels(s, d, func(a, b float64) float64 { return a * b })
	case tables.CompositeClear,
		tables.CompositeSrc,
		tables.CompositeDest,
		tables.CompositeSrcOver,
		tables.CompositeDestOver,
		tables.CompositeSrcIn,
		tables.CompositeDestIn,
		tables.CompositeSrcOut,
		tables.CompositeDestOut,
		tables.CompositeSrcAtop,
		tables.CompositeDestAtop,
		tables.CompositeXor,
		tables.CompositePlus:
		return s
	}

	return s
}

func channels(s, d [3]float64, fn func(float64, float64) float64) [3]float64 {
	for i := range s {
		s[i] = fn(s[i], d[i])
	}

	return s
}

func dodge(s, d float64) float64 {
	if d == 0 {
		return 0
	}

	return min(1, d/(1-s))
}

func softLight(s, d float64) float64 {
	if s <= 0.5 {
		return d - (1-2*s)*d*(1-d)
	}

	v := math.Sqrt(d)
	if d <= 0.25 {
		v = ((16*d-12)*d + 4) * d
	}

	return d + (2*s-1)*(v-d)
}

func hardLight(s, d float64) float64 {
	if s <= 0.5 {
		return 2 * s * d
	}

	return 1 - 2*(1-s)*(1-d)
}

func lum(c [3]float64) float64 {
	return 0.3*c[0] + 0.59*c[1] + 0.11*c[2]
}

func saturation(c [3]float64) float64 {
	return max(c[0], c[1], c[2]) - min(c[0], c[1], c[2])
}

func setSat(c [3]float64, s float64) [3]float64 {
	span := saturation(c)
	if span == 0 {
		return [3]float64{}
	}

	lo := min(c[0], c[1], c[2])
	for i := range c {
		c[i] = (c[i] - lo) * s / span
	}

	return c
}

func setLum(c [3]float64, l float64) [3]float64 {
	delta := l - lum(c)
	lo, hi := min(c[0], c[1], c[2])+delta, max(c[0], c[1], c[2])+delta
	scale := 1.0

	if lo < 0 {
		scale = l / (l - lo)
	} else if hi > 1 {
		scale = (1 - l) / (hi - l)
	}

	for i := range c {
		c[i] = l + (c[i]+delta-l)*scale
	}

	return c
}
