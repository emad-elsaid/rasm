# Theming

Contexts follow the process theme while `ctx.Theme` is nil. Use
`ctx.ThemeSnapshot()` to read the effective theme. Theme and scale setters
invalidate measurements and request a redraw.

## Theme presets

```go
if err := rasm.SetTheme("dark"); err != nil {
	log.Fatal(err)
}
if err := rasm.SetTheme("light"); err != nil {
	log.Fatal(err)
}
if err := rasm.SetTheme("Blender Dark"); err != nil {
	log.Fatal(err)
}
```

Global `rasm.SetTheme` returns an error. Handle it (for example,
`errors.Is(err, rasm.ErrUnknownTheme)`) before assuming the theme changed; an
unknown name leaves the current theme in place. Supported built-in names,
case-insensitively, are `dark`, `default`, `light`, and Blender-prefixed
versions such as `Blender Dark` and `blender_light`. Registered theme names
are supported too.

The light preset uses pale panels and number fields, with dark text inputs,
dropdowns and unchecked boxes. Standard buttons and number fields have a
corner radius of `0.2 × Unit()` (4 px at a 20 px widget height).
For supporting text, use `label.Opt{Muted: true}` so the label follows the
window's theme when it changes. A fixed `Color` overrides this behavior.

Inspect a theme when you need a color:

```go
th := ctx.ThemeSnapshot() // the local override or the active process theme
bg := th.RegionBg
text := th.Text
accent := th.PanelHeader
```

## Context-local theme and scale

```go
if !ctx.SetTheme("light") {
	log.Fatal("unknown theme")
}
ctx.SetScale(1.25)    // this context; clamped to 0.5..4
```

Context `SetTheme` returns `bool`, not `error`: true means the theme was found
and applied, false means the context is nil or the name is unknown. It accepts
`dark`, `light`, or a registered theme name; unlike global `rasm.SetTheme`, it
does not resolve `default` or Blender-prefixed aliases. A successful call pins
the theme to that context, so later global changes do not affect it. Registered
themes can also be pinned with `registry.Apply(ctx, name)`, including their
font and shadow overrides. Global `rasm.SetTheme` applies to unpinned contexts.

## Colors

Widget colors are `rasm.Color` (RGBA in 0..1), which implements `color.Color`,
so stdlib colors convert both ways:

```go
c := rasm.Color{0.2, 0.5, 0.9, 1}
nrgba := c.NRGBA()                 // image/color
same := rasm.ColorOf(color.White)   // anything color.Color
faded := c.WithAlpha(0.5)
```

`rasm.Color` is an alias of `rasm.Color`.

`rasm.Theme` contains the widget color groups (`Regular`, `Option`, `Num`,
`Menu`, `Progress`, `Tab`, ...), region and panel colors, text colors and the
node editor colors. Treat the theme as read-only while drawing.

## Scale and units

```go
rasm.SetScale(1.0) // 0.5 .. 4
unit := rasm.Unit()
pad := rasm.Pad()
px := rasm.Px()
```

`Unit` is Blender's widget unit at the current DPI and scale. Most sizes in
options are in units; `Padding`, `Spacing` and `Size` in pixels are literal
pixels. Changing the scale triggers a relayout.

## Fonts

UI text uses anti-aliasing, fractional advances, gamma correction, pixel-aligned
glyphs and grayscale coverage by default. TrueType hinting is opt-in and
depends on the font. The Text tab in `go run ./cmd/showcase -tab 13` has live
switches and separate fixed OFF/ON samples.

```go
rasm.SetTextMode(rasm.DefaultTextMode | gpu.TextHint)
rasm.SetTextMode(rasm.TextMode() | gpu.TextLCD)
```

`rasm.SetTextMode` applies process-wide. Use `0` for fractional grayscale,
`gpu.TextWholeAdvances` to round spacing, `gpu.TextLinearCoverage` to skip
gamma correction, or `gpu.TextSnap` to align origins. Enable `gpu.TextLCD`
for horizontal RGB filtering. Alpha-preserving surfaces use grayscale automatically.
When changing modes at runtime, request a relayout
and repaint of the window.

```go
rasm.SetFont("Inter")
rasm.SetFontSize(11)

family := rasm.FontFamily()
points := rasm.FontSizePoints()
```

An empty family uses the built-in default. Font lookup falls back through the
registered and system fonts, including `.notdef` for missing glyphs. Changing
the family or size resets measurement caches.

## Icons

The light preset adds a one-pixel outline to automatically tinted SVG icons.
`Theme.IconBorder` controls its opacity from 0 to 255. Explicit tint overrides
and full-color artwork keep their original edges.

```go
button.New("Mesh", button.Opt{Icon: icons.MeshData})
```

## Animations

Both presets use `Theme.Motion` for built-in control transitions. Durations
are `time.Duration` values. Press takes 60 ms, hover 100 ms, colors including
focus and disabled states 120 ms, selection 180 ms, expansion 200 ms and
reordering 220 ms. These ease out. The `toggle.Opt{Switch: true}` thumb uses
a 160 ms ease-in-out transition. Set a duration to zero to snap that role.
`theme.DefaultMotion()` returns a fresh set of these defaults.

Paint transitions start on the first draw after a change and request frames
only while visible and in progress. `anim.SetReducedMotion(true)` and the
`noanim` build tag snap built-in transitions to their targets.
See [plugin paint helpers](plugins.md#shared-options-and-motion).

```go
rasm.SetAnimations(false)
rasm.SetAnimations(true)
```

`rasm.SetAnimations(false)` disables built-in node animations and enables
reduced motion for tweens. To sample a tween at a specific time, drive its
clock explicitly.

Node animations use a context-local clock, defaulting to Rasm time. Override it
with `ctx.SetAnimationClock(func() time.Duration { return elapsed })`; passing `nil`
restores Rasm time. Switching clocks rebases running node animations, preserving
their progress. Widget tweens run on `ctx.Playback`. Use `time.Duration`
for `duration`, `delay`, `repeat_delay`, `visual_duration` and `time_constant`
in transition maps.

`anim.Tween` selects the widget's player automatically. A detached widget
has its own clock (`node.AnimationPlayer()`); mounting transfers its running
motions to the context. Moving directly between parents in the same context
preserves playback. Removing a widget or moving it to another context stops
its old tweens. Create grouped animations with `ctx.Playback.Timeline(vars)`
after mounting the widgets. `Add` returns -1 for a child on another player.

For manual timing, set `ctx.Playback.SetHostClock(true)` and call
`ctx.Playback.Tick(elapsed)` on the UI goroutine. The package functions
`anim.Tick`, `anim.Timeline` and `anim.SetClock` operate on the standalone
player for targets without `AnimationPlayer()`. Drive that player on one
goroutine; rendering a window advances only its own player.

For lower-level control, import `github.com/emad-elsaid/rasm/anim`.
Nodes implement `anim.Target`, so a tween takes the node directly. This
example animates a slider from zero to one. Add `node` to your app's tree:

```go
node := slider.New("Level", 0, slider.Opt{})
vars := anim.DefaultMotionVars()
vars.Duration = 400 * time.Millisecond
vars.Ease, _ = anim.ParseEase("easeOut")
vars.Events = anim.EvMotionComplete
vars.On = func(*anim.Motion, int) { node.SetText("Ready") }
motion := anim.Tween(node, []anim.Track{{
	Prop: anim.PropValue, N: 1, NKeys: 2, Values: []float32{0, 1},
}}, &vars)
motion.Release()
```

`Release` gives up the caller's handle. The timeline keeps the tween alive
until it finishes. To control playback, keep the handle and call `Pause`,
`Resume`, or `Kill` before releasing it. `Events` selects which events reach
`On`. The callback captures `node` directly. Use `Cleanup` for releasing
resources, not for reporting successful playback: it also runs when a tween
is rejected or the engine is disabled.

### Evaluating motion

Use `ease.Eval(t)` to sample an easing curve at normalized time `t`.
For a spring, `pos, vel := spring.Eval(from, to, elapsed)` returns the
position and velocity at the given elapsed time.

`anim.ParseValue(text)` returns `value, unit, relative, ok`. Check `ok`
first. `anim.UnitColor` means all four RGBA components are present;
otherwise the scalar is `value[0]`. The relative sign is `1` for `+=`,
`-1` for `-=`, and `0` for an absolute value.

The `noanim` build tag removes the animation engine at compile time:

```bash
go test -tags noanim ./...
```

## Text effects

Dark enables text shadows by default. Light suppresses them with
`Theme.NoTextShadow`. A custom theme can set `"shadow": true` or
`"shadow": false` explicitly. Use `rd.TextShadow()` to check a renderer's
effective setting and `rasm.TextShadow()` for the process theme.

To enable shadows on the active light preset, call `SetTextShadow` after
selecting it. Selecting the preset again restores its default.

```go
rasm.SetTextShadow(true)
rasm.SetTextShadowStyle(1)
```

`SetTextShadowStyle` sets the style for new renderers: `0` disables shadows,
`1` is for widgets and `3` for titles. The GL and Vulkan presenters reuse
the software raster's glyph coverage masks (a per-glyph atlas with a
whole-run fallback). The software raster remains the exact pixel reference.

## Next

- [Headless Testing](/guide/testing)
- [Raw Rasm and gpu](/guide/raw-rasm)
