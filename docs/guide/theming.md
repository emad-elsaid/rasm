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

Check the error from `rasm.SetTheme` before assuming the theme changed.
Use `errors.Is(err, rasm.ErrUnknownTheme)` to detect an unknown name,
which leaves the current theme in place. The function accepts registered
names and matches built-in names without regard to case. Built-in names
include `dark`, `default`, `light`, and Blender-prefixed versions such as
`Blender Dark` and `blender_light`.

The light preset uses pale panels and number fields, with dark text inputs,
dropdowns, and unchecked boxes. Standard buttons and number fields have a
corner radius of `0.2 × Unit()`, or 4 px at a 20 px widget height.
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

`ctx.SetTheme` returns a `bool` rather than an `error`. It returns `true` when
it finds and applies the theme, or `false` for a nil context or unknown name.
It accepts `dark`, `light`, or a registered theme name. Unlike `rasm.SetTheme`,
it doesn't resolve `default` or Blender-prefixed aliases.

A successful call pins the theme to that context, so later global changes
don't affect it. Use `registry.Apply(ctx, name)` to pin a registered theme
with its font and shadow overrides. Global `rasm.SetTheme` applies to unpinned contexts.

## Colors

`rasm.Color` stores four `float32` values from 0 to 1 for red, green, blue,
and alpha. It implements `color.Color`, so you can convert between widget
colors and standard library colors:

```go
c := rasm.Color{0.2, 0.5, 0.9, 1}
nrgba := c.NRGBA()                 // image/color
same := rasm.ColorOf(color.White)   // anything color.Color
faded := c.WithAlpha(0.5)
```

`rasm.Theme` contains widget color groups such as `Regular`, `Option`, `Num`,
`Menu`, `Progress`, and `Tab`. It also defines colors for regions, panels,
text, and the node editor. Treat the theme as read-only while drawing.

## Scale and units

```go
rasm.SetScale(1.0) // 0.5 .. 4
unit := rasm.Unit()
pad := rasm.Pad()
px := rasm.Px()
```

`Unit` is Blender's widget unit at the current DPI and scale. Most sizes in
options are in units. Pixel values for `Padding`, `Spacing`, and `Size` are
literal pixels. Changing the scale triggers a relayout.

## Fonts

UI text uses anti-aliasing, fractional advances, gamma correction, pixel-aligned
glyphs and grayscale coverage by default. TrueType hinting is opt-in and
depends on the font. The Text tab in `go run ./cmd/showcase -tab 13` has live
switches and separate fixed samples with each setting off and on.

```go
rasm.SetTextMode(rasm.DefaultTextMode | gpu.TextHint)
rasm.SetTextMode(rasm.TextMode() | gpu.TextLCD)
```

`rasm.SetTextMode` applies process-wide. Use `0` for fractional grayscale,
`gpu.TextWholeAdvances` to round spacing, `gpu.TextLinearCoverage` to skip
gamma correction, or `gpu.TextSnap` to align origins. Enable `gpu.TextLCD`
for horizontal filtering of red, green, and blue subpixels.
Alpha-preserving surfaces use grayscale automatically.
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
are `time.Duration` values. Press takes 60 ms, hover takes 100 ms, and color
changes take 120 ms, including when a control gains focus or becomes inactive.
Selection takes 180 ms, expansion takes 200 ms, and reordering takes 220 ms.
These transitions ease out.

The `toggle.Opt{Switch: true}` thumb uses
a 160 ms ease-in-out transition. Set a duration to zero to snap that role.
`theme.DefaultMotion()` returns a fresh set of these defaults.

Paint transitions start on the first draw after a change and request frames
only while visible and in progress. `ctx.Playback.SetReducedMotion(true)` and the
`noanim` build tag snap built-in transitions to their targets.
See [plugin paint helpers](plugins.md#shared-options-and-motion).

```go
ctx.SetAnimations(false)
ctx.SetAnimations(true)
```

`ctx.SetAnimations(false)` disables built-in node animations and enables
reduced motion for tweens in that context. A shared `rasm.TimedImage` has one
playback position. Use separate players for independent video playback.
To sample a tween at a specific time, drive its clock explicitly.

Node animations use a context-local clock, defaulting to Rasm time. Override it
with `ctx.SetAnimationClock(func() time.Duration { return elapsed })`.
Pass `nil` to restore Rasm time. Switching clocks rebases running node animations, preserving
their progress. Widget tweens run on `ctx.Playback`. Use `time.Duration`
for `duration`, `delay`, `repeat_delay`, `visual_duration` and `time_constant`
in transition maps.

`anim.Tween` selects the widget's player automatically. A detached widget
has its own clock at `node.AnimationPlayer()`. Mounting transfers its running
motions to the context. Moving directly between parents in the same context
preserves playback. Removing a widget or moving it to another context stops
its old tweens. Create grouped animations with `ctx.Playback.Timeline(vars)`
after mounting the widgets. `Add` returns -1 for a child on another player.

For manual timing, set `ctx.Playback.SetHostClock(true)` and call
`ctx.Playback.Tick(elapsed)` on the UI goroutine. For standalone targets,
create `player := anim.NewPlayer()` and use `player.Tween`, `player.Timeline`
and `player.Tick` on one goroutine. Rendering a window advances only its own player.

Use `var props anim.Properties` to assign custom property IDs with `props.Prop(name)`.
Use the same registry for targets that exchange IDs. `props.PropName(id)` returns
the registered name. Resetting playback preserves these names.

For lower-level control, import `github.com/emad-elsaid/rasm/anim`.
Nodes implement `anim.PlaybackTarget`, so a tween takes the node directly. This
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
resources, not for reporting successful playback. It also runs when the
engine rejects a tween or when the engine is off.

### Evaluating motion

Use `ease.Eval(t)` to sample an easing curve at normalized time `t`.
For a spring, `pos, vel := spring.Eval(from, to, elapsed)` returns the
position and velocity at the given elapsed time.

`anim.ParseValue(text)` returns `value, unit, relative, ok`. Check `ok`
first. `anim.UnitColor` means `value` contains all four color components,
including alpha. Otherwise, the scalar is `value[0]`. The relative sign is `1` for `+=`,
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
the software raster's glyph coverage masks through a per-glyph atlas with a
whole-run fallback. The software raster remains the exact pixel reference.

## Next

- [Headless Testing](/guide/testing)
- [Raw Rasm and gpu](/guide/raw-rasm)
