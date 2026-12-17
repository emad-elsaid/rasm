// Context-local theme and scale settings.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

type contextStyle struct {
	theme    *Theme
	scale    float32
	scaleSet bool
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
	return IRound(0.8 * float32(ctx.Unit()))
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
	if ctx.style.theme != nil {
		return ctx.style.theme
	}
	if ctx.Theme != nil {
		return ctx.Theme
	}

	return ActiveTheme()
}
