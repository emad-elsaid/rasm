// Context-local theme and scale settings.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

type contextStyle struct {
	text     *themeDef
	palette  *Theme
	scale    float32
	scaleSet bool
}

// InheritResources uses the parent's explicit cache and theme where the child has no override.
func (ctx *Context) InheritResources(parent *Context) {
	if parent == nil || parent == ctx {
		return
	}

	if ctx.images == nil {
		ctx.SetImageCache(parent.images)
	}

	if ctx.Theme == nil && parent.Theme != nil {
		t := *parent.Theme

		ctx.Theme = &t
		ctx.style.palette = &t
		ctx.style.text = parent.themeText()
		ctx.LayoutDirty = true
		ctx.FullDirty = true
		ctx.Request()
	}
}

func (ctx *Context) themeText() *themeDef {
	if ctx == nil || ctx.Theme != ctx.style.palette {
		return nil
	}

	return ctx.style.text
}

func (ctx *Context) styleScale() float32 {
	if ctx != nil && ctx.style.scaleSet {
		return ctx.style.scale
	}

	return settingsNow().scale
}

// Unit returns the standard widget height in pixels at the current scale.
func (ctx *Context) Unit() int {
	return unitForScale(ctx.styleScale())
}

// Px returns the scaled stroke width in pixels, with a minimum of one.
func (ctx *Context) Px() float32 {
	return pxForScale(ctx.styleScale())
}

// Pad returns 40% of a widget unit rounded to whole pixels.
func (ctx *Context) Pad() int {
	return int(FloorF(0.4*float32(ctx.Unit()) + 0.5))
}

// IconSize returns the standard icon side length in pixels.
func (ctx *Context) IconSize() int {
	return IRound(16 * ctx.styleScale())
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

// ThemeSnapshot returns this context's theme, falling back to the active
// process theme when the context has not selected one.
func (ctx *Context) ThemeSnapshot() *Theme {
	if ctx == nil {
		return ActiveTheme()
	}

	if ctx.Theme != nil {
		return ctx.Theme
	}

	if ctx.RD != nil {
		if frame := ctx.RD.currentFrame(); frame != nil {
			return frame.Theme
		}
	}

	return ActiveTheme()
}
