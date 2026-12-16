# Theming

Feature examples use `github.com/emad-elsaid/bui-go/ui/widgets`.

A context owns its theme; the kit also keeps a process-wide default for new
contexts. Theme and scale setters invalidate measurements and redraw the live
contexts.

## Theme presets

```go
if err := kit.SetTheme("dark"); err != nil {
	log.Fatal(err)
}
if err := kit.SetTheme("light"); err != nil {
	log.Fatal(err)
}
if err := kit.SetTheme("Blender Dark"); err != nil {
	log.Fatal(err)
}
```

Global `kit.SetTheme` returns an error. Handle it (for example,
`errors.Is(err, kit.ErrUnknownTheme)`) before assuming the theme changed; an
unknown name leaves the current theme in place. Supported built-in names,
case-insensitively, are `dark`, `default`, `light`, and Blender-prefixed
versions such as `Blender Dark` and `blender_light`. Registered theme names
are supported too.

Inspect a theme when you need a color:

```go
th := ctx.Theme // or kit.ActiveTheme() for the process default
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
`dark`, `light`, or a registered theme name; unlike global `kit.SetTheme`, it
does not resolve `default` or Blender-prefixed aliases. A successful call pins
the theme to that context, so later global changes do not affect it. Registered
and custom themes stay process-wide; global `kit.SetTheme` applies them to
unpinned contexts. Scale can also be overridden per context with
`Context.SetScale`. Font family, font size, text shadow defaults and
custom-theme registration are process-wide; there is no context-local font or
custom-style registry.

## Colors

Widget colors are `kit.Color` (RGBA in 0..1), which implements `color.Color`,
so stdlib colors convert both ways:

```go
c := kit.Color{0.2, 0.5, 0.9, 1}
nrgba := c.NRGBA()                 // image/color
same := kit.ColorOf(color.White)   // anything color.Color
faded := c.WithAlpha(0.5)
```

`ui.Color` is an alias of `kit.Color`.

`kit.Theme` contains the widget color groups (`Regular`, `Option`, `Num`,
`Menu`, `Progress`, `Tab`, ...), region and panel colors, text colors and the
node editor colors. Treat the theme as read-only while drawing.

## Scale and units

```go
kit.SetScale(1.0) // 0.5 .. 4
unit := kit.Unit()
pad := kit.Pad()
px := kit.Px()
```

`Unit` is Blender's widget unit at the current DPI and scale. Most sizes in
options are in units; `Padding`, `Spacing` and `Size` in pixels are literal
pixels. Changing the scale triggers a relayout.

## Fonts

```go
kit.SetFont("Inter")
kit.SetFontSize(11)

family := kit.FontFamily()
points := kit.FontSizePoints()
```

An empty family uses the built-in default. Font lookup falls back through the
registered and system fonts, including `.notdef` for missing glyphs. Changing
the family or size resets measurement caches.

## Icons

```go
id := kit.IconsLookup("MESH_DATA")
name := kit.IconName(id)
```

Enumerate the icon set:

```go
for i := 0; i < kit.IconListCount(); i++ {
	fmt.Println(kit.IconListName(i))
}
```

Widget constructors take icon names as strings, for example
`widgets.Button("Run", widgets.ButtonOpts{Icon: "PLAY"})`. An unknown name renders a blank
icon rather than failing.

## Animations

```go
kit.SetAnimations(false)
kit.SetAnimations(true)
```

Turning animations off makes frames deterministic for screenshots and tests.
Node animations use a context-local clock, defaulting to kit time. Override it
with `ctx.SetAnimationClock(func() float64 { return seconds })`; passing `nil`
restores kit time. Switching clocks rebases running node animations, preserving
their progress. This does not affect the `kit/anim` package's motion clock:
`anim.AnimSetClock(now)` changes that package's process-wide clock.
The `noanim` build tag removes the animation engine at compile time:

```bash
go test -tags noanim ./...
```

## Text effects

```go
kit.SetTextShadow(true)
kit.SetTextShadowStyle(1)
```

Text shadows are used by widget labels and menus. The kit version is a simple
offset. The GL and Vulkan presenters reuse the software raster's glyph coverage
masks (a per-glyph atlas with a whole-run fallback), so text stays on the CPU
coverage path; the software raster remains the exact pixel reference.

## Next

- [Headless Testing](/guide/testing)
- [Raw kit and gpu](/guide/raw-kit)
