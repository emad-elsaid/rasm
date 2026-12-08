# Editors and Templates

These are Blender's data editors and the composite property layouts from the
Python binding.

::: example editors
:::

## Color picker and swatch

::: example colors
:::

The fields above are closed; clicking one opens the full picker popup.
`ColorSwatch` and `ColorPicker` build the same node. Both use `SwatchOpts`
(`ColorPickerOpts` is an alias).

## Color ramp

::: example editor-color-ramp
:::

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

::: example editor-curve
:::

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

::: example editor-normal-ball
:::

```go
ui.NormalBallValue(ball)
ui.SetNormalBallValue(ball, [3]float64{1, 0, 0})
ui.NormalBallSize(ball)
```

## Histogram

::: example editor-histogram
:::

`Channels` is 1 for luma or 3 for interleaved RGB. Replace the data with
`ui.SetHistogramBins`.

## ID selector

::: example editor-id-selector
:::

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

::: example editor-path-field
:::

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
