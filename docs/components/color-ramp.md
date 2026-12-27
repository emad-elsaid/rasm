# Color ramp {#colorramp}

`github.com/emad-elsaid/rasm/widgets/colorramp` provides an editable color ramp.
Add, move, and remove stops, choose interpolation, and edit the active stop.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Initial` | `[]colorramp.ColorStop` | Each stop pairs a position from 0 to 1 with red, green, blue, and alpha values. Pass `nil` for a black-to-white ramp. |
| `InitialInterpolation` | `string` | Choose `"Linear"`, `"Ease"`, `"B-Spline"`, or `"Constant"`. The default is `"Linear"`. |
| `OnChange` | `func([]colorramp.ColorStop)` | Called with stops sorted by position. |

Call `colorramp.SetColorRampInterpolation(ramp, name)` to switch modes.
The setter ignores unknown names. `colorramp.Interpolation(ramp)` returns
the current mode's name.

## Examples

### A three-stop linear ramp

An editable ramp with dark, blue, and warm highlights.

::: example editor-color-ramp
:::

### A stepped color ramp

Constant interpolation creates abrupt transitions between its stops.

::: example editor-color-ramp alternate
:::
