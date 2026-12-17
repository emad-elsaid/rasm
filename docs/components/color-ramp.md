# ColorRamp

`github.com/emad-elsaid/bui-go/kit/widgets/colorramp` provides an editable color ramp.
Add, move, and remove stops, choose interpolation, and edit the active stop.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `stops` | `[]colorramp.ColorStop` | Stop positions (0..1) and RGBA colors; nil uses black-to-white. |
| `Interpolation` | `string` | `"Linear"` (default), `"Ease"`, `"B-Spline"`, or `"Constant"`. |
| `OnChange` | `func([]colorramp.ColorStop)` | Called with stops sorted by position. |
| `StackOpt` | `kit.StackOpt` | Shared description, sizing, visibility, spacing, and padding options. |

## Examples

### A three-stop linear ramp

An editable ramp with dark, blue, and warm highlights.

::: example editor-color-ramp
:::

### A stepped color ramp

Constant interpolation creates abrupt transitions between its stops.

::: example editor-color-ramp alternate
:::
