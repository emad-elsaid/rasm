// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"cmp"
	"math"
	"slices"
	"sort"

	"github.com/go-text/typesetting/font/opentype/tables"
)

type gradientStop struct {
	offset float64
	color  uint32
}

func paletteColor(palette []tables.ColorRecord, index uint16, alpha tables.Fixed214) (uint32, bool) {
	if int(index) >= len(palette) {
		return 0, false
	}

	c := palette[index]
	a := (uint32(c.Alpha)*uint32(max(0, min(alpha, 16384))) + 8192) / 16384

	return premultiply(uint32(c.Red)<<16|uint32(c.Green)<<8|uint32(c.Blue), a), true
}

func gradientColor(stops []gradientStop, extend tables.Extend, t float64) uint32 {
	first, last := stops[0], stops[len(stops)-1]
	span := last.offset - first.offset

	if extend != tables.ExtendPad {
		if span == 0 {
			return 0
		}

		unit := (t - first.offset) / span
		fraction := unit - math.Floor(unit)

		if extend == tables.ExtendReflect && math.Mod(math.Floor(unit), 2) != 0 {
			fraction = 1 - fraction
		}

		t = first.offset + span*fraction
	}

	i := sort.Search(len(stops), func(i int) bool { return stops[i].offset > t })
	if i == 0 {
		return first.color
	}

	if i == len(stops) {
		return last.color
	}

	a, b := stops[i-1], stops[i]
	weight := (t - a.offset) / (b.offset - a.offset)

	return mixLight(a.color, b.color, float64(a.color>>24)*(1-weight), float64(b.color>>24)*weight)
}

func linearPosition(p tables.PaintLinearGradient, x, y float64) float64 {
	dx, dy := float64(p.X2)-float64(p.X0), float64(p.Y2)-float64(p.Y0)
	det := (float64(p.X1)-float64(p.X0))*dy - (float64(p.Y1)-float64(p.Y0))*dx

	return ((x-float64(p.X0))*dy - (y-float64(p.Y0))*dx) / det
}

func radialPosition(p tables.PaintRadialGradient, x, y float64) float64 {
	dx, dy := float64(p.X1)-float64(p.X0), float64(p.Y1)-float64(p.Y0)
	r, dr := float64(p.Radius0), float64(p.Radius1)-float64(p.Radius0)

	x -= float64(p.X0)
	y -= float64(p.Y0)

	a := dx*dx + dy*dy - dr*dr
	b := x*dx + y*dy + r*dr
	c := x*x + y*y - r*r

	if a == 0 {
		t := c / (2 * b)
		if r+dr*t >= 0 {
			return t
		}

		return math.NaN()
	}

	d := math.Sqrt(b*b - a*c)
	t, u := (b+d)/a, (b-d)/a

	if r+dr*max(t, u) >= 0 {
		return max(t, u)
	}

	if r+dr*min(t, u) >= 0 {
		return min(t, u)
	}

	return math.NaN()
}

func gradient(
	paint tables.PaintTable,
	resolve func(uint16, tables.Fixed214) (uint32, bool),
	m tables.Affine2x3,
) func(float64, float64) uint32 {
	var (
		line     tables.ColorLine
		position func(float64, float64) float64
	)

	switch p := paint.(type) {
	case tables.PaintLinearGradient:
		line = p.ColorLine
		position = func(x, y float64) float64 { return linearPosition(p, x, y) }
	case tables.PaintRadialGradient:
		line = p.ColorLine
		position = func(x, y float64) float64 { return radialPosition(p, x, y) }
	case tables.PaintSweepGradient:
		line = p.ColorLine
		position = func(x, y float64) float64 { return sweepPosition(p, x, y) }
	default:
		return nil
	}

	det := float64(m.Xx)*float64(m.Yy) - float64(m.Xy)*float64(m.Yx)
	if det == 0 || len(line.ColorStops) == 0 {
		return nil
	}

	stops := make([]gradientStop, len(line.ColorStops))
	for i, s := range line.ColorStops {
		color, ok := resolve(s.PaletteIndex, s.Alpha)
		if !ok {
			return nil
		}

		stops[i] = gradientStop{float64(s.StopOffset) / 16384, color}
	}

	slices.SortStableFunc(stops, func(a, b gradientStop) int { return cmp.Compare(a.offset, b.offset) })

	return func(x, y float64) uint32 {
		x -= float64(m.Dx)
		y -= float64(m.Dy)

		t := position((x*float64(m.Yy)-y*float64(m.Xy))/det, (y*float64(m.Xx)-x*float64(m.Yx))/det)

		if math.IsNaN(t) || math.IsInf(t, 0) {
			return 0
		}

		return gradientColor(stops, line.Extend, t)
	}
}

func sweepPosition(p tables.PaintSweepGradient, x, y float64) float64 {
	angle := math.Atan2(y-float64(p.CenterY), x-float64(p.CenterX)) / math.Pi
	if angle < 0 {
		angle += 2
	}

	start := 1 + float64(p.StartAngle)/16384
	end := 1 + float64(p.EndAngle)/16384

	if start == end && p.ColorLine.Extend == tables.ExtendPad {
		if angle < start {
			return -math.MaxFloat64
		}

		return math.MaxFloat64
	}

	return (angle - start) / (end - start)
}
