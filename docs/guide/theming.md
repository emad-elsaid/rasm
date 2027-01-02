# Theming

Each context owns its theme, scale, and text settings. Use `ctx.ThemeSnapshot()`
to read the current palette. Changing the theme or scale requests layout
and a redraw for that window.

## Theme presets

```go
if !ctx.SetTheme("light") {
	log.Fatal("unknown theme")
}
```

`rasm.NewContext` reads `RASM_THEME` and defaults to dark.
`ctx.SetTheme` returns `false` for an unknown name and keeps the current
theme. It matches built-in names without regard to case. Built-in names
include `dark`, `default`, `light`, and Blender-prefixed versions such as
`Blender Dark` and `blender_light`.

The light preset uses pale panels and number fields, with dark text inputs,
dropdowns, and unchecked boxes. Standard buttons and number fields have a
corner radius of `0.2 × Unit()`, or about 6 px with the default 28 px unit.
For supporting text, use `text.Text{Muted: true}` so the label follows the
window's theme when it changes. A fixed `Color` overrides this behavior.

Inspect a theme when you need a color:

```go
th := ctx.ThemeSnapshot()
bg := th.RegionBg
text := th.Text
accent := th.PanelHeader
```

## Custom themes

```go
registry := theme.NewRegistry()
if err := registry.LoadFile("themes.json"); err != nil {
	log.Fatal(err)
}
if !ctx.ApplyTheme(registry, "Studio") {
	log.Fatal("unknown theme")
}
```

`ApplyTheme` copies the palette and selects its font and shadow settings.
After reloading the file, call `ApplyTheme` again for each window you want to update.
Use `ctx.ThemeColor` and `ctx.ThemeNum` to read custom keys.

## Colors

Theme colors and widget styles use `color.NRGBA` from `image/color`.
Each channel ranges from 0 to 255. Alpha 0 means transparent.
Color editors use `colors.Color` from `github.com/emad-elsaid/rasm/colors`
to keep fractional values during edits.

```go
ink := color.NRGBA{R: 51, G: 128, B: 230, A: 255}
label.SetColor(ink)
swatch.SetColor(colors.ColorOf(ink))
label.SetColor(swatch.ColorValue().NRGBA())
```

During drawing, `rd.Foreground` and `rd.Background` apply to the current
widget and its descendants. The renderer restores both values before drawing
the next sibling. Setting `rd.Background` alone paints no pixels.
Text and icons use the foreground unless they specify their own color.

`theme.Theme` contains widget color groups such as `Regular`, `Option`, `Num`,
`Menu`, `Progress`, and `Tab`. It also defines colors for regions, panels,
text, and the node editor. Treat the theme as read-only while drawing.

## Scale and units

```go
ctx.SetScale(1.0) // 0.5 .. 4
unit := ctx.Unit()
pad := ctx.Pad()
px := ctx.Px()
```

`Unit` is the standard sizing unit, based on the context's font size and scale.
It's not a forced height. See [Units](/guide/layout#units) for the calculation
and examples. Changing the scale triggers a relayout.

## Fonts

UI text uses anti-aliasing, fractional advances, gamma correction, pixel-aligned
glyphs and grayscale coverage by default. TrueType hinting is opt-in and
depends on the font. The Text tab in `go run ./cmd/showcase -tab 13` has live
switches and separate fixed samples with each setting off and on.

```go
ctx.SetTextMode(rasm.DefaultTextMode | gpu.TextHint)
ctx.SetTextMode(ctx.TextMode() | gpu.TextLCD)
```

Use `0` for fractional grayscale,
`gpu.TextWholeAdvances` to round spacing, `gpu.TextLinearCoverage` to skip
gamma correction, or `gpu.TextSnap` to align origins. Enable `gpu.TextLCD`
for horizontal filtering of red, green, and blue subpixels.
Alpha-preserving surfaces use grayscale automatically.
Changing modes requests layout and a redraw.

```go
ctx.SetFont("Inter")
ctx.SetFontSize(16)

family := ctx.FontFamily()
points := ctx.FontSizePoints()
```

The default size is 16 points. An empty family uses the built-in default.
Font lookup falls back through the registered and system fonts, including
`.notdef` for missing glyphs. Changing the family or size resets measurement
caches.

The context font size also sets the base widget unit. Inherited
`Base.SetFontScale` changes local text sizing and the control's layout unit.
A caption's `FontScale` can also resize its control. The renderer's view scale
applies to the layout unit too.

## Icons

Control icons use 16 pixels at scale 1. They follow the UI or view scale
and shrink to fit when small text makes the control shorter.

The light preset adds a one-pixel outline to automatically tinted SVG icons.
`Theme.IconBorder` controls its opacity from 0 to 255. Explicit tint overrides
and full-color artwork keep their original edges.

```go
rasm.Init(&button.Button{
    String: "Mesh", Icon: icons.MeshData(),
})
```

## Animations

Both presets use `Theme.Motion` for built-in control transitions. Durations
are `time.Duration` values. Press takes 60 ms, hover takes 100 ms, and color
changes take 120 ms, including when a control gains focus or becomes inactive.
Selection takes 180 ms, expansion takes 200 ms, and reordering takes 220 ms.
These transitions ease out.

The `toggle.Toggle{Switch: true}` thumb uses
a 160 ms ease-in-out transition. Set a duration to zero to snap that role.
`theme.DefaultMotion()` returns a fresh set of these defaults.

Paint transitions start on the first draw after a change and request frames
only while visible and in progress. `ctx.Playback.SetReducedMotion(true)` snaps built-in transitions to their targets.
See [plugin paint helpers](plugins.md#shared-fields-and-motion).

```go
ctx.SetAnimations(false)
ctx.SetAnimations(true)
```

`ctx.SetAnimations(false)` disables built-in node animations and enables
reduced motion for tweens in that context. A shared `rasm.TimedImage` has one
playback position. Use separate players for independent video playback.
To sample a tween at a specific time, drive its clock explicitly.

Built-in transitions use `ctx.Now()` by default.
`ctx.SetAnimationClock(func() time.Time { return now })` overrides only
the transition clock. Pass `nil` to restore the default. Switching clocks
preserves transition progress. Numeric animations use `ctx.Playback` separately.

### Animate a value

Import `github.com/emad-elsaid/rasm/anim`. Pass a numeric setter to
`anim.Setter`. The setter updates the widget and requests layout or repaint.
For example, start this animation in a button's click handler:

```go
anim.Setter(card.SetHeight).
    Key(&card.HeightUnits).
    From(card.HeightUnits).To(10).
    Duration(300 * time.Millisecond).
    Ease(anim.EaseInOut).
    Play(card.AnimationPlayer()).Release()
```

A new animation with the same key replaces the previous one on that player.
Use comparable keys and owners such as pointers or strings. `Play` rejects keys
and owners that contain `NaN`.

`Options` replaces the overwrite mode. Apply `Key` after `Options` to enable replacement.
`anim.Bind(get, set)` reads the starting value at playback for a single destination
without `From`. Explicit keyframes supply their own starting value.
`anim.Value(&x)` reads and writes a variable directly and uses its address as the key.
For widget fields, prefer a setter that updates layout or drawing.

Use `anim.New` to share a preset across widgets. Each call to `Play` starts
an independent animation:

```go
pulse := anim.New[float64]().Keyframes(0, 1, 0).Duration(time.Second)
pulse.Setter(first.SetFactor).Play(first.AnimationPlayer()).Release()
pulse.Setter(second.SetFactor).Play(second.AnimationPlayer()).Release()
```

Use `At` for unevenly spaced keyframes, `Spline(anim.CatmullRom)` for a smooth path,
or `Spring(500, 25)` for a spring between two values. Integer setters receive rounded values.
Unequal keyframe intervals can change the speed at a Catmull–Rom knot.
Keep the handle to call `Pause`, `Resume`, `Reverse`, `Restart`, or `Cancel`.
Call `Release` when you finish using the handle, even after `Cancel`.
Playback keeps its own reference. The last release runs `Cleanup`.

For an invalid definition, `Play` runs `Cleanup` immediately and returns `nil`.
Spring endpoints and their difference must be finite `float64` values.
If inherited velocity or inertia travel exceeds the `float64` range, the current animation keeps playing.

### Choose a clock

`node.AnimationPlayer()` returns an `anim.Scope` that follows the widget.
Use `player.For(owner)` to keep playback on a specific player. If the owner
moves, cancel that playback on the original player.
Call `scope.Player()` to get its current player. Passing `ctx.Playback`
directly to `Play` bypasses widget visibility and cancellation on removal.
Use `scope.CancelKey(key)` to cancel the owner's matching animations, including
completed handles that could otherwise restart. `player.CancelKey(key)` stops
only the current driver.

A detached widget has its own clock. Mounting transfers its animations to
the context. Moving directly between parents in the same context preserves
playback. Removing a widget or moving it to another context stops its animations.

For manual timing, set `ctx.Playback.SetHostClock(true)` and call
`ctx.Playback.Tick(ctx.Now())` on the UI goroutine. For standalone animations,
pass `anim.NewPlayer()` to `Play` and call `Tick` on the same goroutine.
Pass a `time.Time` to `Tick`, not the interval between frames.

### Group animations

Create a timeline on the widget's player. `Add` returns the start time or
`-1` for an invalid position or a child on another player.
If `Add` rejects the child, it keeps playing independently unless you cancel it.
Extending a completed timeline continues from its playhead. `Restart` replays
from zero and reclaims each child's key when the child starts.

```go
scope := card.AnimationPlayer()
vars := anim.DefaultMotionVars()
timeline := scope.Player().Timeline(&vars)
child := anim.Setter(card.SetHeight).From(1).To(3).Play(scope)
if timeline.Add(child, "0") < 0 {
    child.Cancel()
}
child.Release()
timeline.Release()
```

### Evaluating motion

Use `ease.Eval(t)` to sample an easing curve at normalized time `t`.
Tweens evaluate the curve at completion too. For example, `wiggle(4)`
returns to the starting value.
For a spring, `pos, vel := spring.Eval(from, to, elapsed)` returns the
position and velocity at the given elapsed time.

`motion.Velocity()` includes playback speed and direction from parent timelines.
It returns zero during a repeat delay. `anim.DefaultInertia(100)` starts at
100 units per second. `Power` multiplies that speed and defaults to 1.
`TimeConstant` controls how quickly the velocity decays.

## Text effects

Dark enables text shadows by default. Light suppresses them with
`Theme.NoTextShadow`. A custom theme can set `"shadow": true` or
`"shadow": false` explicitly. Use `rd.TextShadow()` to check a renderer's
effective setting and `ctx.TextShadow()` for the context.

To enable shadows on the active light preset, call `SetTextShadow` after
selecting it. Selecting the preset again restores its default.

```go
ctx.SetTextShadow(true)
ctx.SetTextShadowStyle(1)
```

`SetTextShadowStyle` sets the style for subsequent frames: `0` disables shadows,
`1` is for widgets and `3` for titles. The GL and Vulkan presenters reuse
the software raster's glyph coverage masks through a per-glyph atlas with a
whole-run fallback. The software raster remains the exact pixel reference.

## Next

- [Headless Testing](/guide/testing)
- [Raw Rasm and gpu](/guide/raw-rasm)
