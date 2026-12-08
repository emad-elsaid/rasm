# Editors and Templates

These are Blender's data editors and the composite property layouts from the
Python binding.

::: example editors
:::

## Color picker and swatch

```go
ui.ColorSwatch("Base Color", ui.Color{0.2, 0.5, 0.9, 1}, ui.SwatchOpts{
	OnChange: func(c ui.Color) { fmt.Println(c) },
})
ui.ColorPicker("Color", ui.Color{0.2, 0.5, 0.9, 1}, ui.ColorPickerOpts{})
```

`ColorPicker` opens the full picker popup; `ColorSwatch` is the compact field.
Both use `SwatchOpts` (`ColorPickerOpts` is an alias).

## Color ramp

```go
ramp := ui.ColorRamp([]ui.ColorStop{
	{Pos: 0, Color: ui.Color{0, 0, 0, 1}},
	{Pos: 1, Color: ui.Color{1, 1, 1, 1}},
}, ui.ColorRampOpts{
	Interpolation: "Linear",
	OnChange: func(stops []ui.ColorStop) {
		fmt.Println(len(stops))
	},
})
```

Interpolations: `"Linear"`, `"Ease"`, `"B-Spline"`, `"Constant"`.

```go
ui.ColorRampStops(ramp)
ui.SetColorRampStops(ramp, stops)
ui.ColorRampActive(ramp)
ui.SetColorRampActive(ramp, 0)
ui.ColorRampAddStop(ramp, 0.5)
ui.ColorRampRemoveStop(ramp)
ui.ColorRampEvaluate(ramp, 0.5)
```

## Curve mapping

```go
curve := ui.CurveMapping([]ui.CurvePoint{
	{X: 0, Y: 0},
	{X: 1, Y: 1},
}, ui.CurveMappingOpts{
	Channels: []string{"C", "R", "G", "B"},
	Height:   ui.Ptr(8.0),
	OnChange: func(channel string, points []ui.CurvePoint) {
		fmt.Println(channel, len(points))
	},
})
```

```go
ui.CurvePoints(curve)
ui.CurvePointsFor(curve, "R")
ui.SetCurvePoints(curve, points)
ui.SetCurvePointsFor(curve, "R", points)
ui.CurveChannels(curve)
ui.SetCurveChannel(curve, "R")
ui.CurveEvaluate(curve, 0.5)
ui.CurveReset(curve)
```

## Normal ball

```go
ball := ui.NormalBall("Normal", [3]float64{0, 0, 1}, ui.NormalBallOpts{
	Size: ui.Ptr(4.0),
	OnChange: func(v [3]float64) {
		fmt.Println(v)
	},
})
```

```go
ui.NormalBallValue(ball)
ui.SetNormalBallValue(ball, [3]float64{1, 0, 0})
ui.NormalBallSize(ball)
```

## Histogram

```go
hist := ui.Histogram([]float64{0.1, 0.4, 0.8, 0.4, 0.1}, ui.HistogramOpts{
	Height:   ui.Ptr(5.0),
	Channels: 1,
})
```

`Channels` is 1 for luma or 3 for interleaved RGB. Replace the data with
`ui.SetHistogramBins`.

## ID selector

```go
ids := ui.IDSelector([]string{"Metal", "Glass"}, "Metal", ui.IDSelectorOpts{
	Icon: "MATERIAL",
	OnChange: func(name string) {
		fmt.Println("selected", name)
	},
	OnNew: func(name string) {
		fmt.Println("created", name)
	},
	OnUnlink: func() {
		fmt.Println("unlinked")
	},
})
```

`StartEmpty` means no data-block is selected. The row contains the browse
dropdown, the editable name, the fake-user toggle and duplicate/unlink buttons.

```go
ui.IDSelectorValue(ids)
ui.SetIDSelectorValue(ids, "Glass")
ui.IDSelectorItems(ids)
ui.SetIDSelectorItems(ids, items)
ui.IDSelectorDuplicate(ids)
ui.IDSelectorUnlink(ids)
```

## Path field

```go
path := ui.PathField("Path", "/tmp", ui.PathFieldOpts{
	Directory: true,
	OnBrowse: func() string {
		return "/home/me/project" // "" means nothing picked
	},
	OnChange: func(p string) {
		fmt.Println(p)
	},
})
```

Without `OnBrowse`, the field opens the native chooser. `Directory` selects
folders instead of files.

```go
ui.PathFieldValue(path)
ui.SetPathFieldValue(path, "/tmp")
ui.PathFieldDirectory(path)
ui.PathFieldBrowse(path)
```

## Next

- [Menus and Popovers](/guide/menus)
- [Screens and Areas](/guide/screens)
