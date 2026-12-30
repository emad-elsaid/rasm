// SPDX-License-Identifier: GPL-3.0-or-later

// Package colors converts and blends straight-alpha UI colors.
package colors

import (
	"image/color"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Clamp limits each straight-alpha RGBA component to [0, 1].
func Clamp(c [4]float32) [4]float32 {
	for i := range c {
		c[i] = scalar.Clamp(c[i], 0, 1)
	}

	return c
}

// RGBA converts byte color components to floats in [0, 1].
func RGBA(c color.NRGBA) [4]float32 {
	return [4]float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(c.A) / 255}
}

// RGBAAlpha converts a byte color to floats and multiplies its opacity by alpha.
func RGBAAlpha(c color.NRGBA, alpha float32) [4]float32 {
	return Fade(RGBA(c), alpha)
}

// Fade multiplies straight-alpha opacity without clamping.
func Fade(c [4]float32, factor float32) [4]float32 {
	c[3] *= factor

	return c
}

// ShadeRGBA adds a normalized offset to RGB, preserving alpha.
func ShadeRGBA(c [4]float32, offset float32) [4]float32 {
	for i := range 3 {
		c[i] = scalar.Clamp(c[i]+offset, 0, 1)
	}

	return c
}

// Over blends c over an opaque background and returns an opaque color.
func Over(c, back color.NRGBA) color.NRGBA {
	mix := func(x, y uint8) uint8 {
		return uint8(float32(y) + float32(int(x)-int(y))*float32(c.A)/255 + 0.5)
	}

	return color.NRGBA{mix(c.R, back.R), mix(c.G, back.G), mix(c.B, back.B), 255}
}

// Shade adds shade to each RGB channel with clamping and preserves alpha.
func Shade(c color.NRGBA, shade int) color.NRGBA {
	c.R = scalar.ClampByte(int(c.R) + shade)
	c.G = scalar.ClampByte(int(c.G) + shade)
	c.B = scalar.ClampByte(int(c.B) + shade)

	return c
}

// ARGB unpacks a straight-alpha 0xAARRGGBB color.
func ARGB(c uint32) color.NRGBA {
	return color.NRGBA{uint8(c >> 16 & 255), uint8(c >> 8 & 255), uint8(c & 255), uint8(c >> 24)}
}

// CopyRGB replaces the RGB channels of dst, preserving its alpha.
func CopyRGB(dst *color.NRGBA, src color.NRGBA) {
	dst.R, dst.G, dst.B = src.R, src.G, src.B
}

// BlendRGB mixes the first three channels in place.
func BlendRGB(c, target *color.NRGBA, fac float32) {
	mix := func(x, y uint8) uint8 {
		return uint8((1-fac)*float32(x) + fac*float32(y))
	}

	c.R, c.G, c.B = mix(c.R, target.R), mix(c.G, target.G), mix(c.B, target.B)
}

// Blend interpolates colors using the fixed-point theme weights.
func Blend(c1, c2 color.NRGBA, fac float32) color.NRGBA {
	faci := int(scalar.Clamp(fac*255+0.5, 0, 255))
	facm := 255 - faci
	mix := func(x, y uint8) uint8 {
		return scalar.ClampByte((faci*int(x) + facm*int(y)) / 256)
	}

	return color.NRGBA{mix(c1.R, c2.R), mix(c1.G, c2.G), mix(c1.B, c2.B), mix(c1.A, c2.A)}
}

// PackARGB packs RGBA bytes into an ARGB pixel.
func PackARGB(c color.NRGBA) uint32 {
	return uint32(c.A)<<24 | uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
}

// ScaleAlpha multiplies opacity in place by a factor in [0, 1], truncating fractional bytes.
func ScaleAlpha(factor float32, inks ...*color.NRGBA) {
	for _, c := range inks {
		c.A = uint8(float32(c.A) * factor)
	}
}

// PackRGB packs normalized channels as 0x00RRGGBB.
func PackRGB(r, g, b float32) uint32 {
	return uint32(scalar.Clamp(r, 0, 1)*255+0.5)<<16 |
		uint32(scalar.Clamp(g, 0, 1)*255+0.5)<<8 |
		uint32(scalar.Clamp(b, 0, 1)*255+0.5)
}

// Normalized reports whether every component is in [0, 1].
func Normalized(c [4]float32) bool {
	for _, v := range c {
		if !(v >= 0 && v <= 1) {
			return false
		}
	}

	return true
}

// ABGR unpacks a 0xAABBGGRR vertex color into 0..1 RGBA.
func ABGR(c uint32) [4]float32 {
	return [4]float32{
		float32(c&0xFF) * (1.0 / 255.0),
		float32((c>>8)&0xFF) * (1.0 / 255.0),
		float32((c>>16)&0xFF) * (1.0 / 255.0),
		float32(c>>24) * (1.0 / 255.0),
	}
}
