# Theming

Feature examples use `github.com/emad-elsaid/bui-go/ui/widgets`.

A context owns its theme; the kit also keeps a process-wide default for new
contexts. Theme and scale setters invalidate measurements and redraw the live
contexts.

## Theme presets

```go
kit.SetTheme("dark")
kit.SetTheme("light")
kit.SetTheme("Blender Dark")
```

`SetTheme` returns `ErrUnknownTheme` for an unknown name and leaves the
current theme in place. Names are case-insensitive; Blender's preset names
work too.

Inspect a theme when you need a color:

```go
th := ctx.Theme // or kit.ActiveTheme() for the process default
bg := th.RegionBg
text := th.Text
accent := th.PanelHeader
```

## Per-window themes

```go
ctx.SetTheme("light") // this window; unaffected by later global changes
```

`ctx.SetTheme` pins `"dark"` or `"light"` to that context, so two windows may
differ. Registered and custom themes stay process-wide: apply those with
`kit.SetTheme`, which every unpinned context picks up.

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
