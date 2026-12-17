// Icons: Blender's SVG icons rasterized on demand and BUI's vector
// icons, plus the text placement of an icon beside a label and the
// small glyphs (tria, chevron, shade helpers).
// Faithful port of kit/intern/kit_draw.c's text/icon section; nanosvg
// is replaced by oksvg+rasterx per the substitution policy (the parsed
// bitmaps are cached exactly like svg_bitmap's SVG_CACHE).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit/icons"
)

// SVGBase is the first ID reserved for SVG icons.
const SVGBase = icons.SVGBase

// IconImage rasterizes a named SVG icon or returns nil for an unknown name.
func IconImage(name string, size int, color [4]float32) *gpu.Pixmap {
	return icons.Image(name, size, color)
}

// IconTint returns the icon's default tint or nil for an untinted icon.
func IconTint(icon int) *[4]float32 {
	return icons.Tint(icon)
}

// IconsLookup returns the icon ID for a name or zero if unknown.
func IconsLookup(name string) int {
	return icons.Lookup(name)
}

// IconListCount returns the number of names in the icon catalog.
func IconListCount() int {
	return icons.ListCount()
}

// IconListName returns the name at a catalog index or an empty string.
func IconListName(i int) string {
	return icons.ListName(i)
}

// IconName returns the name for an icon ID or an empty string if unknown.
func IconName(id int) string {
	return icons.Name(id)
}

func (rd *Renderer) svgIconDraw(idx int, cx, cy float32, c [4]float32, s float32) {
	size := max(int(s+0.5), 1)
	ib := icons.SVGBitmap(idx, size, c)
	if ib == nil {
		return
	}
	x := FloorF(cx - float32(ib.W)*0.5 + 0.5)
	y := FloorF(cy - float32(ib.H)*0.5 + 0.5)
	rd.R.DrawImage(x, y, float32(ib.W), float32(ib.H), ib, nil, c[3], 0)
}

// Icon is bk_icon: draw an icon centered at cx, cy.
func (rd *Renderer) Icon(icon int, cx, cy float32, color *[4]uint8, alpha, size float32) {
	svg := icon >= SVGBase && icon < SVGBase+icons.SVGCount()
	if !svg && !icons.HasVector(icon) {
		return
	}
	s := size
	if s <= 0 {
		s = float32(rd.IconSize())
	}
	var c [4]float32

	switch tint := icons.Tint(icon); {
	case color != nil:
		c = RGBA(*color)
	case tint != nil:
		c = *tint
	default:
		c = RGBA(rd.Theme.Text)
		if !svg {
			c[3] *= 0.9
		}
	}
	c[3] *= alpha
	if svg {
		if c[3] > 0 {
			rd.svgIconDraw(icon-SVGBase, cx, cy, c, s)
		}

		return
	}
	rd.drawVectorIcon(icon, FloorF(cx-s*0.5+0.5), FloorF(cy-s*0.5+0.5), s, c)
}

// Tria is bk_tria: 'h' right, 'v' down, 'l' left, 't' up.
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

// ColorOver is bk_color_over: c over back.
func ColorOver(c, back [4]uint8) (out [4]uint8) {
	for k := range 3 {
		out[k] = uint8(float32(back[k]) + float32(int(c[k])-int(back[k]))*float32(c[3])/255 + 0.5)
	}
	out[3] = 255

	return out
}

// ColorShade is bk_color_shade.
func ColorShade(c [4]uint8, shade int) (out [4]uint8) {
	for k := range 3 {
		out[k] = uint8(ClampI(int(c[k])+shade, 0, 255))
	}
	out[3] = c[3]

	return out
}

// ChevronDown is bk_chevron_down.
func (rd *Renderer) ChevronDown(cx, cy float32, col [4]uint8) {
	c := RGBA(col)
	s := 0.16 * float32(rd.Unit())
	lw := max(1.2, 0.08*float32(rd.Unit()))
	rd.R.Line(cx-s, cy-s*0.45, cx, cy+s*0.55, lw, c)
	rd.R.Line(cx, cy+s*0.55, cx+s, cy-s*0.45, lw, c)
}

func (rd *Renderer) drawVectorIcon(id int, x, y, s float32, color [4]float32) {
	lw := max(1, s*0.085)
	px := func(v float32) float32 { return x + v*s }
	py := func(v float32) float32 { return y + v*s }

	vops := icons.VectorOps(id)
	for i := range vops {
		op := &vops[i]
		var c [4]float32
		if op.ColorMode == 2 {
			c = op.RGBA
			c[3] *= color[3]
		} else {
			c = color
			if op.ColorMode == 1 {
				c[3] *= op.K
			}
		}

		a := op.A
		switch op.Kind {
		case icons.Line:
			rd.R.Line(px(a[0]), py(a[1]), px(a[2]), py(a[3]), lw*a[4], c)
		case icons.Poly:
			n := min(op.NPts, 32)

			pts := make([][2]float32, n)
			for k := range n {
				p := icons.Point(op, k)
				pts[k] = [2]float32{px(p[0]), py(p[1])}
			}
			rd.R.Polygon(pts, c)
		case icons.Disc:
			rd.R.Circle(px(a[0]), py(a[1]), a[2]*s, 0, c)
		case icons.Ring:
			rd.R.Ellipse(px(a[0]), py(a[1]), a[2]*s, a[3]*s, lw*a[4], c)
		case icons.Rect:
			rd.R.FillRect(px(a[0]), py(a[1]), a[2]*s, a[3]*s, c)
		case icons.Frame:
			rd.R.Widget(px(a[0]), py(a[1]), a[2]*s, a[3]*s, a[4]*s, CnrAll, nil, nil, &c, lw*a[5], nil)
		case icons.Box:
			rd.R.RoundRect(px(a[0]), py(a[1]), a[2]*s, a[3]*s, a[4]*s, c)
		}
	}
}

// IconsDraw is bk_icons_draw: one of BUI's vector icons at x, y.
func (rd *Renderer) IconsDraw(id int, x, y, s float32, color [4]float32) {
	if !icons.HasVector(id) {
		return
	}
	rd.drawVectorIcon(id, x, y, s, color)
}

// -- text with icons --------------------------------------------------

func textIconLeftCX(rd *Renderer, r Rect) float32 {
	return float32(r.Xmin) + 0.2*float32(rd.Unit()) + float32(rd.IconSize())*0.5
}

// TextIcon is bk_text_icon: an icon and its label, or the text alone.
func (rd *Renderer) TextIcon(r Rect, s string, icon int, color [4]uint8, align int, enabled bool) {
	alpha := float32(1)
	if !enabled {
		alpha = 0.5
	}
	rd.textIconAlpha(r, s, icon, color, align, alpha)
}

// ChoiceTextIcon dims idle toggle and enum icons without dimming their labels.
func (rd *Renderer) ChoiceTextIcon(r Rect, s string, icon int, color [4]uint8, align, state int) {
	alpha := float32(1)
	if state&STDisabled != 0 {
		alpha = 0.5
	}
	if state&(STSelect|STHover) == 0 {
		alpha *= 0.75
		if IconTint(icon) != nil {
			alpha *= 0.8
		}
	}
	rd.textIconAlpha(r, s, icon, color, align, alpha)
}

func (rd *Renderer) textIconAlpha(r Rect, s string, icon int, color [4]uint8, align int, alpha float32) {
	if icon == 0 {
		rd.TextIn(r, s, color, align, false)

		return
	}
	var tint *[4]uint8
	if IconTint(icon) == nil {
		tint = &[4]uint8{color[0], color[1], color[2], 255}
	}
	if s == "" {
		rd.Icon(icon, TextIconCX(r, s), float32(r.Ymin)+float32(r.H())*0.5, tint, alpha, 0)

		return
	}
	// Blender's widget_draw_icon reserves a left slot before aligning the label.
	rd.Icon(icon, textIconLeftCX(rd, r), float32(r.Ymin)+float32(r.H())*0.5, tint, alpha, 0)
	r.Xmin += rd.IconSize() + IRound(2*rd.Scale())
	rd.TextIn(r, s, color, align, false)
}

// TextIconCX is bk_text_icon_cx.
func TextIconCX(r Rect, label string) float32 {
	if label != "" {
		return float32(r.Xmin) + 0.2*float32(Unit()) + float32(IconSize())*0.5
	}

	return float32(r.Xmin) + float32(r.W())*0.5
}

// TextLabelX is bk_text_label_x.
func TextLabelX(r Rect) int {
	return r.Xmin + IconSize() + IRound(2*Scale())
}

// TextWidthN is BK_text_width with an explicit length (bytes).
func (rd *Renderer) TextWidthN(s string, n int) float32 {
	if n < 0 || n > len(s) {
		n = len(s)
	}

	return rd.TextWidth(s[:n], false)
}

// TextUnderline is bk_text_underline: the menu key's underline.
func (rd *Renderer) TextUnderline(index int) {
	rd.Underline = index
	rd.UnderlineEnd = index + 1
}

// TextUnderlineRange selects the byte range [start, end) to underline.
func (rd *Renderer) TextUnderlineRange(start, end int) {
	rd.Underline = start
	rd.UnderlineEnd = end
}
