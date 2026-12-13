# Editors and Templates

Feature examples use `github.com/emad-elsaid/bui-go/ui/editors`, `github.com/emad-elsaid/bui-go/ui/templates`.

These are Blender's data editors and the composite property layouts from the
upstream component API.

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
editors.ColorRampStops(ramp)
editors.SetColorRampStops(ramp, stops)
editors.ColorRampActive(ramp)
editors.SetColorRampActive(ramp, 0)
editors.ColorRampAddStop(ramp, 0.5)
editors.ColorRampRemoveStop(ramp)
editors.ColorRampEvaluate(ramp, 0.5)
```

## Curve mapping

::: example editor-curve
:::

```go
editors.CurvePoints(curve)
editors.CurvePointsFor(curve, "R")
editors.SetCurvePoints(curve, points)
editors.SetCurvePointsFor(curve, "R", points)
editors.CurveChannels(curve)
editors.SetCurveChannel(curve, "R")
editors.CurveEvaluate(curve, 0.5)
editors.CurveReset(curve)
```

## Normal ball

::: example editor-normal-ball
:::

```go
editors.NormalBallValue(ball)
editors.SetNormalBallValue(ball, [3]float64{1, 0, 0})
editors.NormalBallSize(ball)
```

## Histogram

::: example editor-histogram
:::

`Channels` is 1 for luma or 3 for interleaved RGB. Replace the data with
`editors.SetHistogramBins`.

## ID selector

::: example editor-id-selector
:::

An empty value means no data-block is selected. The row contains the browse
dropdown, the editable name, the fake-user toggle and duplicate/unlink buttons.

```go
templates.IDSelectorValue(ids)
templates.SetIDSelectorValue(ids, "Glass")
templates.IDSelectorItems(ids)
templates.SetIDSelectorItems(ids, items)
templates.IDSelectorDuplicate(ids)
templates.IDSelectorUnlink(ids)
```

## Path field

::: example editor-path-field
:::

Without `OnBrowse`, the field opens the native chooser. `Directory` selects
folders instead of files.

```go
templates.PathFieldValue(path)
templates.SetPathFieldValue(path, "/tmp")
templates.PathFieldDirectory(path)
templates.PathFieldBrowse(path)
```

## Next

- [Menus and Popovers](/guide/menus)
- [Screens and Areas](/guide/screens)
