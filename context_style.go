// SPDX-License-Identifier: GPL-3.0-or-later

// Context-local theme and scale settings.

package rasm

import "github.com/emad-elsaid/rasm/gpu"

type contextStyle struct {
	fallback      *Theme
	fallbackLight bool
	light         bool
	shadow        *bool
	fontFamily    *string
	fontPoints    float32
	textMode      *gpu.TextMode
	text          *themeDef
	palette       *Theme
	scale         float32
}

// InheritResources shares the parent's GPU, image cache and theme unless overridden.
func (ctx *Context) InheritResources(parent *Context) {
	if parent == nil || parent == ctx {
		return
	}

	if ctx.gpu == nil && parent.gpu != nil {
		if ctx.RD != nil {
			ctx.RD.closeShaders()
		}

		ctx.gpu = parent.gpu
	}

	if ctx.images == nil {
		ctx.SetImageCache(parent.images)
	}

	if ctx.Theme == nil && parent.Theme != nil {
		ctx.applyTheme(*parent.Theme, parent.themeText(), parent.ThemeIsLight())
	}
}

func (ctx *Context) themeText() *themeDef {
	if ctx == nil || ctx.Theme != ctx.style.palette {
		return nil
	}

	return ctx.style.text
}

// Unit returns the standard widget height in pixels at the current scale.
func (ctx *Context) Unit() int {
	return unitForScale(ctx.Scale())
}

// Px returns the scaled stroke width in pixels, with a minimum of one.
func (ctx *Context) Px() float32 {
	return pxForScale(ctx.Scale())
}

// Pad returns 40% of a widget unit rounded to whole pixels.
func (ctx *Context) Pad() int {
	return int(FloorF(0.4*float32(ctx.Unit()) + 0.5))
}

// IconSize returns the standard icon side length in pixels.
func (ctx *Context) IconSize() int {
	return IRound(16 * ctx.Scale())
}

func unitForScale(scale float32) int {
	dpi := int(72*scale + 1e-4)
	px := max(1, dpi/64)

	return IRound(18*(float32(dpi)/72)) + 2*px
}

func pxForScale(scale float32) float32 {
	dpi := int(72*scale + 1e-4)

	return float32(max(1, dpi/64))
}

// ThemeSnapshot returns the frame palette or the context's selected theme.
func (ctx *Context) ThemeSnapshot() *Theme {
	if ctx == nil {
		return DefaultTheme()
	}

	if ctx.RD != nil {
		if frame := ctx.RD.currentFrame(); frame != nil {
			return frame.Theme
		}
	}

	if ctx.Theme != nil {
		return ctx.Theme
	}

	if ctx.style.fallback == nil {
		return DefaultTheme()
	}

	return ctx.style.fallback
}
