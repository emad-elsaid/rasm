// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
)

// IconImage rasterizes an SVG icon, returning nil for an absent or primitive icon.
func IconImage(icon icons.Icon, size int, color [4]float32) *gpu.Pixmap {
	return icon.SVGBitmapWithBorder(size, color, 0)
}

func (rd *Renderer) svgIconDraw(icon icons.Icon, cx, cy float32, c [4]float32, s float32, border uint8) {
	size := max(int(s+0.5), 1)
	cache := &rd.icons

	if rd.Ctx != nil && rd.Ctx.RD != nil {
		cache = &rd.Ctx.RD.icons
	}

	ib := cache.Bitmap(icon, size, c, border)

	if ib == nil {
		return
	}

	x := FloorF(cx - float32(ib.W)*0.5 + 0.5)
	y := FloorF(cy - float32(ib.H)*0.5 + 0.5)
	rd.R.DrawImage(x, y, float32(ib.W), float32(ib.H), ib, nil, c[3], 0)
}

// Icon draws an icon centered at (cx, cy).
func (rd *Renderer) Icon(icon icons.Icon, cx, cy float32, color *[4]uint8, alpha, size float32) {
	if icon.IsZero() {
		return
	}

	svg := icon.IsSVG()
	s := size

	if s <= 0 {
		s = float32(rd.IconSize())
	}

	var (
		c      [4]float32
		border uint8
	)

	switch tint := icon.Tint(); {
	case color != nil:
		c = RGBA(*color)
	case tint != nil:
		c = *tint
		border = rd.Theme.IconBorder
	default:
		c = RGBA(rd.Theme.Text)
		if !svg {
			c[3] *= 0.9
		}
	}

	c[3] *= alpha
	if svg {
		if c[3] > 0 {
			rd.svgIconDraw(icon, cx, cy, c, s, border)
		}

		return
	}

	icon.DrawVector(rd.R, FloorF(cx-s*0.5+0.5), FloorF(cy-s*0.5+0.5), s, c)
}

// DisclosureArrow rotates a right-facing indicator down as its item expands.
func (rd *Renderer) DisclosureArrow(key any, open bool, cx, cy float32, color [4]uint8, alpha, size float32) {
	f := rd.Tween(key, float32(Btoi(open)), rd.Theme.Motion.Expansion)
	if f == 0 || f == 1 {
		name := icons.RightArrow()
		if f == 1 {
			name = icons.DownArrowHlt()
		}

		rd.Icon(name, cx, cy, &color, alpha, size)

		return
	}

	if size <= 0 {
		size = float32(rd.IconSize())
	}

	s, c := math.Sincos(float64(f) * math.Pi / 2)
	x, y := float32(c)*size/8, float32(s)*size/8

	ink := RGBAAlpha(color, alpha)
	for _, side := range [...]float32{-2, 2} {
		rd.R.Line(cx-x-side*y, cy-y+side*x, cx+x, cy+y, size/16, ink)
	}
}

// TurningTriangle turns a right-facing arrow through a fraction of a quarter turn.
func (rd *Renderer) TurningTriangle(f, cx, cy float32, color [4]float32, size float32) {
	if size <= 0 {
		size = float32(rd.IconSize())
	}

	s, c := math.Sincos(float64(f) * math.Pi / 2)
	x, y := float32(c)*size*.25, float32(s)*size*.25
	rd.R.Polygon([][2]float32{
		{cx - x*.65 + y, cy - y*.65 - x},
		{cx - x*.65 - y, cy - y*.65 + x},
		{cx + x, cy + y},
	}, color)
}

// Tria draws a triangle pointing right ('h'), down ('v'), left ('l') or up ('t').
func (rd *Renderer) Tria(cx, cy float32, dir byte, c [4]float32, size float32) {
	s := size
	if s <= 0 {
		s = 0.18 * float32(rd.Unit())
	}

	a, b := s*0.5, s*0.7
	p := [3][2]float32{}

	switch dir {
	case 'v':
		p[0] = [2]float32{cx - s, cy - a}
		p[1] = [2]float32{cx + s, cy - a}
		p[2] = [2]float32{cx, cy + b}
	case 'l':
		p[0] = [2]float32{cx + a, cy - s}
		p[1] = [2]float32{cx + a, cy + s}
		p[2] = [2]float32{cx - b, cy}
	case 't':
		p[0] = [2]float32{cx - s, cy + a}
		p[1] = [2]float32{cx + s, cy + a}
		p[2] = [2]float32{cx, cy - b}
	default: // 'h'
		p[0] = [2]float32{cx - a, cy - s}
		p[1] = [2]float32{cx - a, cy + s}
		p[2] = [2]float32{cx + b, cy}
	}

	rd.R.Polygon(p[:], c)
}

// ColorOver blends c over an opaque background and returns an opaque color.
func ColorOver(c, back [4]uint8) (out [4]uint8) {
	for k := range 3 {
		out[k] = uint8(float32(back[k]) + float32(int(c[k])-int(back[k]))*float32(c[3])/255 + 0.5)
	}

	out[3] = 255

	return out
}

// ColorShade adds shade to each RGB channel with clamping and preserves alpha.
func ColorShade(c [4]uint8, shade int) (out [4]uint8) {
	for k := range 3 {
		out[k] = colorByte(int(c[k]) + shade)
	}

	out[3] = c[3]

	return out
}

// ChevronDown draws a downward chevron scaled to the UI unit.
func (rd *Renderer) ChevronDown(cx, cy float32, col [4]uint8) {
	c := RGBA(col)
	s := 0.16 * float32(rd.Unit())
	lw := max(1.2, 0.08*float32(rd.Unit()))
	rd.R.Line(cx-s, cy-s*0.45, cx, cy+s*0.55, lw, c)
	rd.R.Line(cx, cy+s*0.55, cx+s, cy-s*0.45, lw, c)
}

func textIconLeftCX(rd *Renderer, r Rect) float32 {
	return float32(r.Xmin) + 0.2*float32(rd.Unit()) + float32(rd.IconSize())*0.5
}

// TextIcon draws a label with an optional icon, dimming the icon when disabled.
func (rd *Renderer) TextIcon(r Rect, s string, icon icons.Icon, color [4]uint8, align int, enabled bool) {
	alpha := float32(1)
	if !enabled {
		alpha = 0.5
	}

	rd.textIconAlpha(r, s, icon, color, align, alpha)
}

// ChoiceTextIcon dims idle toggle and enum icons without dimming their labels.
func (rd *Renderer) ChoiceTextIcon(r Rect, s string, icon icons.Icon, color [4]uint8, align, state int) {
	alpha := float32(1)
	if state&STDisabled != 0 {
		alpha = 0.5
	}

	if state&(STSelect|STHover) == 0 {
		alpha *= 0.75
		if icon.Tint() != nil {
			alpha *= 0.8
		}
	}

	rd.textIconAlpha(r, s, icon, color, align, alpha)
}

func (rd *Renderer) textIconAlpha(r Rect, s string, icon icons.Icon, color [4]uint8, align int, alpha float32) {
	if icon.IsZero() {
		rd.TextIn(r, s, color, align, false)

		return
	}

	var tint *[4]uint8

	if icon.Tint() == nil {
		tint = &[4]uint8{color[0], color[1], color[2], 255}
	}

	if s == "" {
		rd.Icon(icon, TextIconCX(r, s), float32(r.Ymin)+float32(r.H())*0.5, tint, alpha, 0)

		return
	}

	// Reserve space on the left before aligning the label.
	rd.Icon(icon, textIconLeftCX(rd, r), float32(r.Ymin)+float32(r.H())*0.5, tint, alpha, 0)

	r.Xmin += rd.IconSize() + IRound(2*rd.Scale())
	rd.TextIn(r, s, color, align, false)
}

// TextIconCX returns the icon center along the x-axis, centering unlabeled icons in r.
func TextIconCX(r Rect, label string) float32 {
	if label != "" {
		return float32(r.Xmin) + 0.2*float32(Unit()) + float32(IconSize())*0.5
	}

	return float32(r.Xmin) + float32(r.W())*0.5
}

// TextLabelX returns the left edge of the label after the icon and its padding.
func TextLabelX(r Rect) int {
	return r.Xmin + IconSize() + 2
}

// TextWidthN measures the first n bytes of s, using all of s if n is out of range.
func (rd *Renderer) TextWidthN(s string, n int) float32 {
	if n < 0 || n > len(s) {
		n = len(s)
	}

	return rd.TextWidth(s[:n], false)
}

// TextUnderline selects the menu shortcut byte to underline.
func (rd *Renderer) TextUnderline(index int) {
	rd.Underline = index
	rd.UnderlineEnd = index + 1
}

// TextUnderlineRange selects the byte range [start, end) to underline.
func (rd *Renderer) TextUnderlineRange(start, end int) {
	rd.Underline = start
	rd.UnderlineEnd = end
}
