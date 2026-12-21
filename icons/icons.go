// SPDX-License-Identifier: GPL-3.0-or-later

package icons

import (
	"image"
	"math"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/srwiley/rasterx"
)

// shared: all SVG artwork uses the same palette indexed by icon kind.
var svgTints = [9][4]float32{
	{0, 0, 0, 0},
	{0xcc / 255.0, 0xcc / 255.0, 0xcc / 255.0, 1}, // scene
	{1, 1, 1, 1}, // collection
	{0xe1 / 255.0, 0x96 / 255.0, 0x58 / 255.0, 1}, // object
	{0x00 / 255.0, 0xd4 / 255.0, 0xa3 / 255.0, 1}, // object data
	{0x74 / 255.0, 0xa2 / 255.0, 0xff / 255.0, 1}, // modifier
	{0xcc / 255.0, 0x66 / 255.0, 0x70 / 255.0, 1}, // shading
	{0xcc / 255.0, 0xad / 255.0, 0x63 / 255.0, 1}, // folder
	{204 / 255.0, 48 / 255.0, 72 / 255.0, 1},      // fund
}

// Name returns the original Blender name, or an empty string for the zero value.
func (icon Icon) Name() string {
	if icon.IsZero() {
		return ""
	}

	return icon.name
}

// IsSVG reports whether the icon has precompiled SVG artwork.
func (icon Icon) IsSVG() bool {
	return !icon.IsZero() && icon.width > 0
}

// Tint returns the theme color for an icon with a preset tint.
func (icon Icon) Tint() *[4]float32 {
	if icon.IsZero() || icon.kind <= 0 {
		return nil
	}

	c := svgTints[icon.kind]

	return &c
}

type cacheKey struct {
	icon  Icon
	size  int
	color uint32
}

const svgCacheMax = 1024

// Cache reuses rasterized artwork within one renderer.
type Cache struct {
	entries map[cacheKey]*gpu.Pixmap
}

func rasterizeSVG(icon Icon, size int) *image.RGBA {
	vbW, vbH := float32(icon.width), float32(icon.height)
	if vbW <= 0 || vbH <= 0 {
		return nil
	}

	// Fit wide keycaps and off-grid artwork into the 1600-unit grid.
	grid := float32(1600)
	if longest := max(vbW, vbH); longest > 1800 || longest < 100 {
		grid = longest
	}

	sc := float32(size) / grid
	w := max(1, int(math.Ceil(float64(vbW*sc))))
	h := max(1, int(math.Ceil(float64(vbH*sc))))

	sc = float32(w) / vbW

	target := rasterx.Identity.Scale(float64(w)/icon.width, float64(vbH*sc)/icon.height)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	dasher := rasterx.NewDasher(w, h, scanner)
	icon.draw(dasher, target)

	return img
}

// SVGBitmapWithBorder adds a one-pixel black outline behind tinted artwork.
func (icon Icon) SVGBitmapWithBorder(size int, c [4]float32, border uint8) *gpu.Pixmap {
	return (*Cache)(nil).Bitmap(icon, size, c, border)
}

// Bitmap rasterizes an icon at the requested size, tint and border opacity.
func (cache *Cache) Bitmap(icon Icon, size int, c [4]float32, border uint8) *gpu.Pixmap {
	if !icon.IsSVG() {
		return nil
	}

	size = max(1, size)

	colored := icon.kind < 0

	var rgb uint32

	if !colored {
		rgb = uint32(c[0]*255+0.5)<<16 | uint32(c[1]*255+0.5)<<8 | uint32(c[2]*255+0.5)
	}

	key := cacheKey{icon, size, rgb | uint32(border)<<24}

	if cache != nil {
		if p := cache.entries[key]; p != nil {
			return p
		}
	}

	img := rasterizeSVG(icon, size)
	if img == nil {
		return nil
	}

	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	pix := make([]uint32, w*h)
	cr, cg, cb := rgb>>16, (rgb>>8)&0xFF, rgb&0xFF

	for i := range w * h {
		r, g, b, a := img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3]
		if colored {
			pix[i] = uint32(a)<<24 | uint32(r)<<16 | uint32(g)<<8 | uint32(b)

			continue
		}

		aa := tintCoverage(r, g, b, a)

		pix[i] = aa<<24 | ((cr*aa+127)/255)<<16 | ((cg*aa+127)/255)<<8 | ((cb*aa)+127)/255
	}

	if border != 0 && !colored {
		pix = outlineSVG(pix, w, h, border)

		w += 2
		h += 2
	}

	p := &gpu.Pixmap{PX: pix, W: w, H: h, Format: gpu.PixmapARGB}

	if cache != nil {
		cache.put(key, p)
	}

	return p
}

func (cache *Cache) put(key cacheKey, p *gpu.Pixmap) {
	if cache.entries == nil || len(cache.entries) >= svgCacheMax*3/4 {
		cache.entries = make(map[cacheKey]*gpu.Pixmap)
	}

	cache.entries[key] = p
}

func tintCoverage(r, g, b, a uint8) uint32 {
	// Multiply grayscale coverage by alpha before applying the tint.
	var sr, sg, sb int

	if a != 0 {
		sr = min(255, (int(r)*255+int(a)/2)/int(a))
		sg = min(255, (int(g)*255+int(a)/2)/int(a))
		sb = min(255, (int(b)*255+int(a)/2)/int(a))
	}

	gray := 0.2126*float32(sr) + 0.7152*float32(sg) + 0.0722*float32(sb)

	return min(uint32(gray*float32(a)/255+0.5), 255)
}

func outlineSVG(src []uint32, w, h int, opacity uint8) []uint32 {
	stride := w + 2
	dst := make([]uint32, stride*(h+2))

	for i, pixel := range src {
		center := (i/w+1)*stride + i%w + 1
		alpha := (pixel >> 24) * uint32(opacity) / 255

		for _, j := range [...]int{center - 1, center + 1, center - stride, center + stride} {
			dst[j] = max(dst[j], alpha<<24)
		}
	}

	for i, pixel := range src {
		center := (i/w+1)*stride + i%w + 1
		behind := (dst[center] >> 24) * (255 - pixel>>24) / 255

		dst[center] = pixel + behind<<24
	}

	return dst
}
