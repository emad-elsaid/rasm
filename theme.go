// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"
	"strings"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/theme"
)

type (
	// WCol defines colors and shading for one widget family.
	WCol = theme.WCol
	// Theme groups widget styles and editor colors.
	Theme = theme.Theme
)

// DefaultTheme returns a private copy of the dark preset.
func DefaultTheme() *Theme {
	t := theme.DarkTheme()

	return &t
}

// themeFromName accepts case-insensitive dark and light names with an optional Blender prefix.
func themeFromName(name string) int {
	s := strings.ToLower(name)
	if strings.HasPrefix(s, "blender") {
		s = strings.TrimLeft(s[len("blender"):], " _-")
	}

	switch s {
	case "dark", "default":
		return 0
	case "light":
		return 1
	}

	return -1
}

// SetTheme selects a built-in preset, leaving the context unchanged for unknown names.
func (ctx *Context) SetTheme(name string) bool {
	if ctx == nil {
		return false
	}

	switch themeFromName(name) {
	case 0:
		ctx.applyTheme(theme.DarkTheme(), nil, false)
	case 1:
		ctx.applyTheme(theme.LightTheme(), nil, true)
	default:
		return false
	}

	return true
}

// Apply copies a registered theme or built-in preset into ctx.
func (r *ThemeRegistry) Apply(ctx *Context, name string) bool {
	if ctx == nil {
		return false
	}

	if d := r.lookup(name); d != nil {
		ctx.applyTheme(d.theme, d, d.light)

		return true
	}

	return ctx.SetTheme(name)
}

// ThemeName returns the selected registry name or preset.
func (ctx *Context) ThemeName() string {
	if d := ctx.themeText(); d != nil {
		return d.name
	}

	return ctx.ThemeMode()
}

// ThemeMode returns the underlying preset name.
func (ctx *Context) ThemeMode() string {
	if ctx.ThemeIsLight() {
		return "light"
	}

	return "dark"
}

// ThemeIsLight reports whether the selected theme uses the light preset.
func (ctx *Context) ThemeIsLight() bool {
	if ctx == nil {
		return false
	}

	if ctx.Theme == nil {
		return ctx.style.fallbackLight
	}

	return ctx.Theme == ctx.style.palette && ctx.style.light
}

func (ctx *Context) applyTheme(t Theme, d *themeDef, light bool) {
	ctx.Theme = &t
	ctx.style.palette = &t
	ctx.style.text = d
	ctx.style.light = light
	ctx.style.shadow = nil
	ctx.MeasureReset()
}

// DefaultTextMode aligns glyphs to pixels with grayscale coverage.
const DefaultTextMode = gpu.TextSnap

// ClampF limits v to the inclusive range [lo, hi].
func ClampF(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}

	if v > hi {
		return hi
	}

	return v
}

// SetScale clamps the UI scale to [0.5, 4].
func (ctx *Context) SetScale(scale float32) {
	if ctx == nil {
		return
	}

	ctx.style.scale = ClampF(scale, 0.5, 4)
	ctx.MeasureReset()
}

// Scale returns the UI scale, defaulting to one.
func (ctx *Context) Scale() float32 {
	if ctx != nil && ctx.style.scale > 0 {
		return ctx.style.scale
	}

	return 1
}

// SetTextShadow overrides the current theme's shadow preference until the next theme selection.
func (ctx *Context) SetTextShadow(on bool) {
	ctx.style.shadow = &on
	ctx.FullDirty = true
	ctx.Request()
}

// TextShadow reports whether this context draws text shadows.
func (ctx *Context) TextShadow() bool {
	if ctx != nil && ctx.style.shadow != nil {
		return *ctx.style.shadow
	}

	return !ctx.ThemeSnapshot().NoTextShadow
}

// SetTextShadowStyle selects the shadow filter for subsequent frames.
func (ctx *Context) SetTextShadowStyle(style int) {
	ctx.RD.Shadow = style
	ctx.FullDirty = true
	ctx.Request()
}

// Px returns the default stroke width in pixels.
func Px() float32 {
	return 1
}

// Unit returns the default widget height in pixels.
func Unit() int {
	return 20
}

// SetFont overrides the theme's font family.
func (ctx *Context) SetFont(family string) {
	ctx.style.fontFamily = &family
	ctx.MeasureReset()
}

// FontFamily returns the selected font family.
func (ctx *Context) FontFamily() string {
	if ctx != nil && ctx.style.fontFamily != nil {
		return *ctx.style.fontFamily
	}

	if d := ctx.themeText(); d != nil {
		return d.fontFamily
	}

	return ""
}

// SetTextMode selects text rendering flags; zero enables fractional grayscale.
func (ctx *Context) SetTextMode(mode gpu.TextMode) {
	ctx.style.textMode = &mode
	ctx.MeasureReset()
}

// TextMode returns the selected text rendering flags.
func (ctx *Context) TextMode() gpu.TextMode {
	if ctx != nil && ctx.style.textMode != nil {
		return *ctx.style.textMode
	}

	return DefaultTextMode
}

// SetFontSize overrides the theme's font size, clamped to [6, 48] points.
func (ctx *Context) SetFontSize(points float32) {
	ctx.style.fontPoints = ClampF(points, 6, 48)
	ctx.MeasureReset()
}

// FontSizePoints returns the unscaled font size in points.
func (ctx *Context) FontSizePoints() float32 {
	if ctx != nil && ctx.style.fontPoints > 0 {
		return ctx.style.fontPoints
	}

	if d := ctx.themeText(); d != nil && d.fontSize > 0 {
		return d.fontSize
	}

	return 11
}

// Pad returns the horizontal text margin in pixels.
func Pad() int {
	return int(FloorF(0.4*float32(Unit()) + 0.5))
}

// IRound rounds to the nearest integer, breaking ties toward positive infinity.
func IRound(v float32) int {
	return int(FloorF(v + 0.5))
}

// FloorF returns the greatest integer no larger than v.
func FloorF(v float32) float32 {
	return float32(math.Floor(float64(v)))
}

// RGBA converts byte color components to floats in [0, 1].
func RGBA(c [4]uint8) [4]float32 {
	return [4]float32{float32(c[0]) / 255, float32(c[1]) / 255, float32(c[2]) / 255, float32(c[3]) / 255}
}

// RGBAAlpha converts a byte color to floats and multiplies its opacity by alpha.
func RGBAAlpha(c [4]uint8, alpha float32) [4]float32 {
	out := RGBA(c)

	out[3] *= alpha

	return out
}

func (rd *Renderer) textFlags(bold bool) int {
	if bold {
		return gpu.FontBold | int(rd.TextMode())
	}

	return int(rd.TextMode())
}

// IconSize scales the 16-pixel icon slot independently of widget borders.
func IconSize() int {
	return 16
}

// Label alignment options.
const (
	AlignLeft   = 0
	AlignCenter = 1
	AlignRight  = 2
)
