// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/theme"
)

type (
	// WCol defines colors and shading for one widget family.
	WCol = theme.WCol
	// Theme groups widget styles and editor colors.
	Theme = theme.Theme
)

// shared: app and render goroutines read the same active theme and generation.
var (
	initialTheme = theme.DarkTheme
	activeTheme  atomic.Pointer[Theme]
	themeName    atomic.Pointer[string]
	themeLight   atomic.Bool
	themeGen     atomic.Int32
	themeMarked  atomic.Bool // a theme was chosen: RASM_THEME no longer applies
)

// ActiveTheme returns the current read-only theme snapshot.
func ActiveTheme() *Theme {
	if t := activeTheme.Load(); t != nil {
		return t
	}

	activeTheme.CompareAndSwap(nil, &initialTheme)

	return activeTheme.Load()
}

// setActiveTheme installs a new immutable theme snapshot.
func setActiveTheme(t Theme) {
	activeTheme.Store(&t)
}

// updateActiveTheme clones the live theme, applies fn and publishes it; fn reruns on a lost race.
func updateActiveTheme(fn func(*Theme)) {
	for {
		old := ActiveTheme()
		t := *old
		fn(&t)

		if activeTheme.CompareAndSwap(old, &t) {
			return
		}
	}
}

func setThemeName(name string) {
	themeName.Store(&name)
}

// ThemeGen returns the generation contexts use to detect theme changes.
func ThemeGen() int {
	return int(themeGen.Load())
}

// ThemeName returns the active theme name, defaulting to dark.
func ThemeName() string {
	themeEnvInit()

	if p := themeName.Load(); p != nil {
		return *p
	}

	return "dark"
}

// ErrUnknownTheme is returned for a theme name that resolves to nothing.
var ErrUnknownTheme = errors.New("unknown theme") // shared: callers can distinguish lookup failures from bad files.

// SetTheme selects a registered theme or preset, leaving the theme unchanged on ErrUnknownTheme.
func SetTheme(name string) error {
	themeMarked.Store(true) // Even an invalid choice suppresses RASM_THEME.

	if name == "" {
		return fmt.Errorf("%w: empty name", ErrUnknownTheme)
	}

	if setRegisteredTheme(name) {
		return nil
	}

	t := themeFromName(name)
	if t < 0 {
		return fmt.Errorf("%w: %q", ErrUnknownTheme, name)
	}

	themeFrom(t)

	return nil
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

// shared: serialize startup theme selection from RASM_THEME across contexts.
var themeEnvMu sync.Mutex

func themeEnvInit() {
	themeEnvMu.Lock()
	defer themeEnvMu.Unlock()

	if themeMarked.Load() {
		return
	}

	themeMarked.Store(true)

	env := os.Getenv("RASM_THEME")
	if env == "" {
		return
	}

	if t := themeFromName(env); t > 0 { // Dark is already the default.
		themeFrom(t)
	}
}

func themeFrom(light int) {
	themeLight.Store(light != 0)

	if themeLight.Load() {
		setActiveTheme(theme.LightTheme)
		setThemeName("light")
	} else {
		setActiveTheme(theme.DarkTheme)
		setThemeName("dark")
	}

	setActiveThemeDef(nil)
	resetAppliedText() // leaving a custom theme that set the text
	themeChanged()
}

// SetTheme pins a preset or a theme from the default registry to this context.
func (ctx *Context) SetTheme(name string) bool {
	return defaultThemes.Apply(ctx, name)
}

// Apply pins a palette and its text settings to ctx without changing process defaults.
func (r *ThemeRegistry) Apply(ctx *Context, name string) bool {
	if ctx == nil {
		return false
	}

	var (
		t    Theme
		text *themeDef
	)

	switch {
	case strings.EqualFold(name, "dark"):
		t = theme.DarkTheme
	case strings.EqualFold(name, "light"):
		t = theme.LightTheme
	default:
		found := r.lookup(name)
		if found == nil {
			return false
		}

		t = materializeTheme(found)
		text = found
	}

	ctx.Theme = &t
	ctx.style.palette = &t
	ctx.style.text = text
	ctx.themeSeen = int32(ThemeGen())

	MeasureReset()

	ctx.LayoutDirty = true
	ctx.FullDirty = true
	ctx.Request()

	return true
}

// ThemeIsLight reports whether the active theme uses the light preset.
func ThemeIsLight() bool {
	return themeLight.Load()
}

// -- metrics ----------------------------------------------------------
// The scale, font and shadow settings are read from render and app
// goroutines alike; writers publish a new immutable snapshot.

type runtimeSettings struct {
	scale       float32
	fontPoints  float32
	fontFamily  string
	textMode    gpu.TextMode
	shadow      bool
	forceShadow bool
}

// DefaultTextMode aligns glyphs to pixels with grayscale coverage.
const DefaultTextMode = gpu.TextSnap

// shared: contexts inherit a common snapshot of application style defaults.
var currentSettings atomic.Pointer[runtimeSettings]

func settingsNow() *runtimeSettings {
	if s := currentSettings.Load(); s != nil {
		return s
	}

	s := &runtimeSettings{scale: 1, fontPoints: 11, shadow: true, textMode: DefaultTextMode}
	currentSettings.CompareAndSwap(nil, s)

	return currentSettings.Load()
}

func updateSettings(fn func(*runtimeSettings)) {
	for {
		old := settingsNow()
		s := *old
		fn(&s)

		if currentSettings.CompareAndSwap(old, &s) {
			return
		}
	}
}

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

// SetScale clamps the default UI scale to [0.5, 4].
func SetScale(scale float32) {
	updateSettings(func(s *runtimeSettings) { s.scale = ClampF(scale, 0.5, 4) })
	MeasureReset()
}

// Scale returns the default UI scale.
func Scale() float32 {
	return settingsNow().scale
}

// SetScale sets the scale used by this context, clamped to [0.5, 4].
func (ctx *Context) SetScale(scale float32) {
	if ctx == nil {
		return
	}

	ctx.style.scale = ClampF(scale, 0.5, 4)
	ctx.style.scaleSet = true

	MeasureReset()

	ctx.LayoutDirty = true
	ctx.FullDirty = true
	ctx.Request()
}

// Scale returns this context's scale or the process default when unset.
func (ctx *Context) Scale() float32 {
	if ctx != nil && ctx.style.scaleSet {
		return ctx.style.scale
	}

	return Scale()
}

// SetTextShadow enables or disables text shadows.
func SetTextShadow(on bool) {
	updateSettings(func(s *runtimeSettings) {
		s.shadow = on
		s.forceShadow = on && ActiveTheme().NoTextShadow
	})
}

// shared: SetTextShadowStyle sets the default for all text renderers.
var defaultShadow atomic.Int32

func init() {
	defaultShadow.Store(1)
}

// SetTextShadowStyle sets the default text shadow style.
func SetTextShadowStyle(style int) {
	defaultShadow.Store(int32(style))
}

// TextShadowStyle returns the default text shadow style.
func TextShadowStyle() int {
	return int(defaultShadow.Load())
}

// TextShadow reports whether text shadows are enabled.
func TextShadow() bool {
	return textShadowFor(ActiveTheme())
}

func textShadowFor(t *Theme) bool {
	s := settingsNow()

	return s.shadow && (!t.NoTextShadow || s.forceShadow)
}

func dpi() int {
	return int(72*settingsNow().scale + 1e-4)
}

// Px returns the scaled pixel size, with a minimum of one pixel.
func Px() float32 {
	return float32(max(1, dpi()/64))
}

// Unit returns the widget height in pixels, 20 at scale 1.
func Unit() int {
	return IRound(18*(float32(dpi())/72)) + 2*int(Px())
}

// SetFont selects the UI font family and clears cached measurements.
func SetFont(family string) {
	updateSettings(func(s *runtimeSettings) { s.fontFamily = family })
	MeasureReset()
}

// FontFamily returns the current UI font family.
func FontFamily() string {
	return settingsNow().fontFamily
}

// SetTextMode selects UI text rendering for subsequent frames; zero restores fractional grayscale.
func SetTextMode(mode gpu.TextMode) {
	updateSettings(func(s *runtimeSettings) { s.textMode = mode })
	MeasureReset()
}

// TextMode reports the current UI text rendering flags.
func TextMode() gpu.TextMode {
	return settingsNow().textMode
}

// SetFontSize clamps the UI font size to [6, 48] points.
func SetFontSize(points float32) {
	updateSettings(func(s *runtimeSettings) { s.fontPoints = ClampF(points, 6, 48) })
	MeasureReset()
}

// FontSizePoints returns the UI font size in points.
func FontSizePoints() float32 {
	return settingsNow().fontPoints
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

func textFlags(bold bool) int {
	if bold {
		return gpu.FontBold | int(TextMode())
	}

	return int(TextMode())
}

// IconSize scales the 16-pixel icon slot independently of widget borders.
func IconSize() int {
	return IRound(16 * Scale())
}

// Label alignment options.
const (
	AlignLeft   = 0
	AlignCenter = 1
	AlignRight  = 2
)
