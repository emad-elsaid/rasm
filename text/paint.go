// SPDX-License-Identifier: GPL-3.0-or-later

package text

import "github.com/go-text/typesetting/font/opentype/tables"

// Rasm selects the default variation instance for both outlines and paints.
func defaultPaint(paint tables.PaintTable) tables.PaintTable {
	switch p := paint.(type) {
	case tables.PaintVarSolid:
		return tables.PaintSolid{PaletteIndex: p.PaletteIndex, Alpha: p.Alpha}
	case tables.PaintVarLinearGradient:
		return tables.PaintLinearGradient{
			ColorLine: defaultStops(p.ColorLine),
			X0:        p.X0,
			Y0:        p.Y0,
			X1:        p.X1,
			Y1:        p.Y1,
			X2:        p.X2,
			Y2:        p.Y2,
		}
	case tables.PaintVarRadialGradient:
		return tables.PaintRadialGradient{
			ColorLine: defaultStops(p.ColorLine),
			X0:        p.X0,
			Y0:        p.Y0,
			X1:        p.X1,
			Y1:        p.Y1,
			Radius0:   p.Radius0,
			Radius1:   p.Radius1,
		}
	case tables.PaintVarSweepGradient:
		return tables.PaintSweepGradient{
			ColorLine:  defaultStops(p.ColorLine),
			CenterX:    p.CenterX,
			CenterY:    p.CenterY,
			StartAngle: p.StartAngle,
			EndAngle:   p.EndAngle,
		}
	}

	return defaultTransform(paint)
}

func defaultTransform(paint tables.PaintTable) tables.PaintTable {
	switch p := paint.(type) {
	case tables.PaintVarTransform:
		m := p.Transform

		return tables.PaintTransform{
			Paint:     p.Paint,
			Transform: tables.Affine2x3{Xx: m.Xx, Xy: m.Xy, Yx: m.Yx, Yy: m.Yy, Dx: m.Dx, Dy: m.Dy},
		}
	case tables.PaintVarTranslate:
		return tables.PaintTranslate{Paint: p.Paint, Dx: p.Dx, Dy: p.Dy}
	case tables.PaintVarScale:
		return tables.PaintScale{Paint: p.Paint, ScaleX: p.ScaleX, ScaleY: p.ScaleY}
	case tables.PaintVarScaleAroundCenter:
		return tables.PaintScaleAroundCenter{
			Paint:   p.Paint,
			ScaleX:  p.ScaleX,
			ScaleY:  p.ScaleY,
			CenterX: p.CenterX,
			CenterY: p.CenterY,
		}
	case tables.PaintVarScaleUniform:
		return tables.PaintScaleUniform{Paint: p.Paint, Scale: p.Scale}
	case tables.PaintVarScaleUniformAroundCenter:
		return tables.PaintScaleUniformAroundCenter{
			Paint:   p.Paint,
			Scale:   p.Scale,
			CenterX: p.CenterX,
			CenterY: p.CenterY,
		}
	case tables.PaintVarRotate:
		return tables.PaintRotate{Paint: p.Paint, Angle: p.Angle}
	case tables.PaintVarRotateAroundCenter:
		return tables.PaintRotateAroundCenter{Paint: p.Paint, Angle: p.Angle, CenterX: p.CenterX, CenterY: p.CenterY}
	case tables.PaintVarSkew:
		return tables.PaintSkew{Paint: p.Paint, XSkewAngle: p.XSkewAngle, YSkewAngle: p.YSkewAngle}
	case tables.PaintVarSkewAroundCenter:
		return tables.PaintSkewAroundCenter{
			Paint:      p.Paint,
			XSkewAngle: p.XSkewAngle,
			YSkewAngle: p.YSkewAngle,
			CenterX:    p.CenterX,
			CenterY:    p.CenterY,
		}
	}

	return paint
}

func defaultStops(line tables.VarColorLine) tables.ColorLine {
	stops := make([]tables.ColorStop, len(line.ColorStops))
	for i, s := range line.ColorStops {
		stops[i] = tables.ColorStop{StopOffset: s.StopOffset, PaletteIndex: s.PaletteIndex, Alpha: s.Alpha}
	}

	return tables.ColorLine{ColorStops: stops, Extend: line.Extend}
}
