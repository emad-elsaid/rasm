// The theme, the metrics, and the drawing helpers the widget classes
// share. Faithful port of the BKTheme/BKWCol structs, the metrics of
// kit_intern.h and kit_draw.c's clip stack and text-in-rect.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"math"
	"os"
	"strings"

	"github.com/emad-elsaid/bui-go/gpu"
)

// WCol is a widget color set (Blender's uiWidgetColors).
type WCol struct {
	Outline, OutlineSel, Inner, InnerSel, Item, Text, TextSel [4]uint8
	Shaded                                                    uint8
	Shadetop                                                  int16
	Shadedown                                                 int16
	Roundness                                                 float32
	// what BUI adds over Blender's: theme "border.width" and friends
	BorderExtra   float32 // the outline is 1 + this wide; <= -1: no outline
	SquareCorners uint8   // CNR_* corners drawn square whatever the layout asks
	NoEmboss      uint8   // nonzero: no emboss line under the widget
}

// Theme is BKTheme.
type Theme struct {
	Regular, Tool, Toggle, Radio, Option, Textfield, Num, Numslider, Menu,
	Pulldown, MenuBack, MenuItem, ListItem, Box, Scroll, Progress, Tooltip,
	Tab, PieMenu, Curve WCol
	RegionBg, HeaderBg, TabsBg                         [4]uint8
	PanelHeader, PanelBack, PanelSubBack, PanelOutline [4]uint8
	Text, TextHi, Emboss, Cursor, Selection            [4]uint8
	MenuShadowFac                                      float32
	MenuShadowWidth                                    int
	PanelRoundness                                     float32
	FileBack, FileText, FileHeader, FileRowAlternate   [4]uint8
	NodeBack, NodeGrid, NodeWire, NodeBody, NodeOutline,
	NodeSelected, NodeActive [4]uint8
	AreaHeader                                       [4]uint8
	EditorBorder, EditorOutline, EditorOutlineActive [4]uint8
}

// The active theme, its generation and its mode are read from render and
// app goroutines alike; every write replaces an immutable snapshot.
var (
	activeTheme atomic.Pointer[Theme]
	themeName   atomic.Pointer[string]
	themeLight  atomic.Bool
	themeGen    atomic.Int32
	themeMarked atomic.Bool // a theme was chosen: BUI_THEME no longer applies
)

func init() {
	t := DarkTheme
	activeTheme.Store(&t)
	n := "dark"
	themeName.Store(&n)
}

// ActiveTheme returns the live theme (bk_theme). Treat it as read-only.
func ActiveTheme() *Theme {
	if t := activeTheme.Load(); t != nil {
		return t
	}
	t := DarkTheme
	activeTheme.CompareAndSwap(nil, &t)
	return activeTheme.Load()
}

// setActiveTheme installs a new immutable theme snapshot.
func setActiveTheme(t Theme) { activeTheme.Store(&t) }

// updateActiveTheme clones the live theme, applies fn and publishes it.
func updateActiveTheme(fn func(*Theme)) {
	t := *activeTheme.Load()
	fn(&t)
	activeTheme.Store(&t)
}

func setThemeName(name string) { themeName.Store(&name) }

// ThemeGen is BK_theme_generation: contexts redraw when it moves.
func ThemeGen() int { return int(themeGen.Load()) }

// ThemeName is BK_theme_name.
func ThemeName() string {
	themeEnvInit()
	if p := themeName.Load(); p != nil {
		return *p
	}
	return ""
}

// ErrUnknownTheme is returned for a theme name that resolves to nothing.
var ErrUnknownTheme = errors.New("unknown theme")

// SetTheme is BK_set_theme: an unknown name leaves the theme in place and
// returns ErrUnknownTheme. "dark"/"light", any case; Blender's preset names
// work too ("Blender Dark", "blender_light"). Every context relayouts and redraws.
func SetTheme(name string) error {
	themeMarked.Store(true) // bk_theme_mark_set, even for an unknown name
	if name == "" {         // only a NULL name becomes dark in the C; "" is unknown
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

// themeFromName is bk_theme_from_name: -1 unknown, 0 dark, 1 light.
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

// themeEnvInit is bk_theme_env_init: BUI_THEME names the first theme
// unless SetTheme already chose one. Registered names win over the
// presets; the C's `t > 0` skips dark because dark is the default.
var themeEnvMu sync.Mutex

func themeEnvInit() {
	themeEnvMu.Lock()
	defer themeEnvMu.Unlock()
	if themeMarked.Load() {
		return
	}
	themeMarked.Store(true)
	env := os.Getenv("BUI_THEME")
	if env == "" {
		return
	}
	if t := themeFromName(env); t > 0 { // C applies only a non-default preset
		themeFrom(t)
	}
}

func themeFrom(light int) {
	themeLight.Store(light != 0)
	if themeLight.Load() {
		setActiveTheme(LightTheme)
		setThemeName("light")
	} else {
		setActiveTheme(DarkTheme)
		setThemeName("dark")
	}
	activeDef = nil
	resetAppliedText() // leaving a custom theme that set the text
	themeChanged()
}

// SetTheme gives this context its own theme, so windows may differ.
// Registered and custom themes stay process-wide; "dark" and "light"
// are per context.
func (ctx *Context) SetTheme(name string) bool {
	if ctx == nil {
		return false
	}
	var t Theme
	switch {
	case strings.EqualFold(name, "dark"):
		t = DarkTheme
	case strings.EqualFold(name, "light"):
		t = LightTheme
	default:
		return false
	}
	ctx.Theme = &t
	ctx.ThemePinned = true
	ctx.themeSeen = int32(ThemeGen())
	MeasureReset()
	ctx.LayoutDirty = true
	ctx.FullDirty = true
	ctx.request()
	return true
}

// ThemeIsLight is bk_theme_is_light.
func ThemeIsLight() bool { return themeLight.Load() }

// -- metrics ----------------------------------------------------------
// The scale, font and shadow settings are read from render and app
// goroutines alike; writers publish a new immutable snapshot.

type runtimeSettings struct {
	scale      float32
	fontPoints float32
	fontFamily string
	shadow     bool
}

var currentSettings atomic.Pointer[runtimeSettings]

func init() {
	currentSettings.Store(&runtimeSettings{scale: 1, fontPoints: 11, shadow: true})
}

func settingsNow() *runtimeSettings {
	if s := currentSettings.Load(); s != nil {
		return s
	}
	s := &runtimeSettings{scale: 1, fontPoints: 11, shadow: true}
	currentSettings.CompareAndSwap(nil, s)
	return currentSettings.Load()
}

func updateSettings(fn func(*runtimeSettings)) {
	s := *settingsNow()
	fn(&s)
	currentSettings.Store(&s)
}

func ClampF(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// SetScale is BK_set_scale (1 = 20 px widgets), clamped to [0.5, 4].
func SetScale(scale float32) {
	updateSettings(func(s *runtimeSettings) { s.scale = ClampF(scale, 0.5, 4) })
	MeasureReset()
}

// Scale is BK_scale.
func Scale() float32 { return settingsNow().scale }

// SetTextShadow is BK_set_text_shadow.
func SetTextShadow(on bool) {
	updateSettings(func(s *runtimeSettings) { s.shadow = on })
}

// defaultShadow is bk_text_shadow: 0 none, 1 the widget drop shadow,
// 3 the 3x3 blurred one (panel titles). New renderers start with it;
// widgets set their own rd.Shadow around their text.
var defaultShadow atomic.Int32

func init() { defaultShadow.Store(1) }

// SetTextShadowStyle is a direct bk_text_shadow assignment.
func SetTextShadowStyle(style int) { defaultShadow.Store(int32(style)) }

// TextShadowStyle returns bk_text_shadow.
func TextShadowStyle() int { return int(defaultShadow.Load()) }

// TextShadow is BK_text_shadow.
func TextShadow() bool { return settingsNow().shadow }

// dpi is bk_dpi: U.dpi = int(72 * scale).
func dpi() int { return int(72*settingsNow().scale + 1e-4) }

// Px is bk_px: U.pixelsize = max(1, dpi / 64) in integer division.
func Px() float32 { return float32(max(1, dpi()/64)) }

// Unit is bk_unit: round(18 * dpi/72) + 2*pixelsize. Scale 1 -> 20.
func Unit() int {
	return IRound(18*(float32(dpi())/72)) + 2*int(Px())
}

// SetFont is BK_set_font: the cached widths are of the old family.
func SetFont(family string) {
	updateSettings(func(s *runtimeSettings) { s.fontFamily = family })
	MeasureReset()
}

// FontFamily is bk_font_family.
func FontFamily() string { return settingsNow().fontFamily }

// SetFontSize is BK_set_font_size, in points, clamped to [6, 48].
func SetFontSize(points float32) {
	updateSettings(func(s *runtimeSettings) { s.fontPoints = ClampF(points, 6, 48) })
	MeasureReset()
}

// FontSizePoints is BK_font_size_points.
func FontSizePoints() float32 { return settingsNow().fontPoints }

// Pad is bk_pad: UI_TEXT_MARGIN_X * widget_unit.
func Pad() int { return int(FloorF(0.4*float32(Unit()) + 0.5)) }

// spaceY is Blender's uiStyle buttonspacey.
func spaceY() int { return max(1, IRound(2*settingsNow().scale)) }

// spaceX is Blender's uiStyle buttonspacex.
func spaceX() int { return IRound(0.2 * float32(Unit())) }

func IRound(v float32) int { return int(FloorF(v + 0.5)) }

func FloorF(v float32) float32 { return float32(math.Floor(float64(v))) }

// -- drawing (kit_draw.c's BKDraw) -------------------------------------
// The frame state and every drawing primitive live in renderer.go and
// draw.go; they are methods on *Renderer now.

// RGBA converts a theme byte color to floats (bk_rgba).
func RGBA(c [4]uint8) [4]float32 {
	return [4]float32{float32(c[0]) / 255, float32(c[1]) / 255, float32(c[2]) / 255, float32(c[3]) / 255}
}

// RGBAAlpha is bk_rgba_alpha.
func RGBAAlpha(c [4]uint8, alpha float32) [4]float32 {
	out := RGBA(c)
	out[3] *= alpha
	return out
}

func textFlags(bold bool) int {
	if bold {
		return gpu.FontBold
	}
	return 0
}

// IconSize is bk_icon_size.
func IconSize() int { return IRound(0.8 * float32(Unit())) }

// Label alignment (BK_ALIGN_*).
const (
	AlignLeft   = 0
	AlignCenter = 1
	AlignRight  = 2
)
