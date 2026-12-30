// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// WidgetBase describes a widget in screen coordinates with y increasing downward.
type WidgetBase struct {
	Rect            [4]float32 // x, y, w, h of the outer shape
	Rad, Radi       float32    // outer / inner corner radius
	Corners         int        // Corner* mask
	Inner1          [4]float32 // shade start: top (or left when ShadeHorizontal)
	Inner2          [4]float32 // shade end: bottom (or right)
	Outline         [4]float32
	Emboss          [4]float32
	ShadeHorizontal bool
	AlphaChecker    bool    // checkerboard under the inner color
	Pixelsize       float32 // Outline width in pixels.
}

func (p *WidgetBase) shade(t float32, keep bool) paint {
	return paintFrom(keepAlpha(keep), colors.Lerp(p.Inner1, p.Inner2, t))
}

func (p *WidgetBase) paintInterior(dst *uint32, sx, sy, px1, ci float32, pIn paint, gradient, keep bool) {
	x, y, w := p.Rect[0], p.Rect[1], p.Rect[2]
	if p.AlphaChecker {
		cell := int((sx-x)/colorfield.CheckerSize) + int((sy-y)/colorfield.CheckerSize)
		putCov(dst, paintFrom(keepAlpha(keep), colorfield.Checker(cell&1 != 0)), ci, keep)
	}

	pi := pIn

	if gradient && p.ShadeHorizontal {
		t := scalar.Clamp((sx-(x+px1))/max(1, w-2*px1), 0, 1)

		pi = p.shade(t, keep)
	}

	putCov(dst, pi, ci, keep)
}

func (p *WidgetBase) baseEdges(
	row []uint32,
	x0, x1, spanA, spanB int,
	sy float32,
	outer, inner roundedBox,
	px1 float32,
	inks widgetPaint,
	gradient, keep bool,
) {
	for px := x0; px < x1; px++ {
		if px == spanA && spanA < spanB {
			px = spanB - 1

			continue
		}

		sx := float32(px) + 0.5
		d := outer.distance(sx, sy)
		co := scalar.Clamp(0.5-d, 0, 1)

		if inks.hasEmboss && sy > outer.cy {
			de := outer.distance(sx, sy-px1)
			ec := scalar.Clamp(0.5-de, 0, 1) - co

			if ec > 0 {
				putCov(&row[px], inks.emboss, ec, keep)
			}
		}

		if co <= 0 {
			continue
		}

		di := inner.distance(sx, sy)
		ci := min(co, scalar.Clamp(0.5-di, 0, 1))

		if inks.hasInner && ci > 0 {
			p.paintInterior(&row[px], sx, sy, px1, ci, inks.inner, gradient, keep)
		}

		if inks.hasOutline && co-ci > 0 {
			putCov(&row[px], inks.outline, co-ci, keep)
		}
	}
}

func (p *WidgetBase) pixelSize() float32 {
	if !(p.Pixelsize > 0) { // NaN pixel size defaults to one.
		return 1
	}

	return p.Pixelsize
}

func (p *WidgetBase) paints(keep bool) widgetPaint {
	return widgetPaint{
		inner:      paintFrom(keepAlpha(keep), p.Inner1),
		outline:    paintFrom(keepAlpha(keep), p.Outline),
		emboss:     paintFrom(keepAlpha(keep), p.Emboss),
		hasInner:   p.Inner1[3] > 0 || p.Inner2[3] > 0 || p.AlphaChecker,
		hasOutline: p.Outline[3] > 0,
		hasEmboss:  p.Emboss[3] > 0,
	}
}
