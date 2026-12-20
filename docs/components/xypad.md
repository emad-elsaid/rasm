# XY Pad

`xypad.New(label, x, y, opt)` edits two coordinates with one gesture.
Click or drag the crosshair. X increases to the right and Y increases upward.

## Position a light

::: example xypad
:::

`X` and `Y` each accept an `xypad.Axis` with `Min`, `Max` and `Step`.
Each axis defaults to continuous input from 0 to 1. A positive step snaps
pointer input relative to the axis minimum and sets the keyboard increment.

Arrows adjust the corresponding axis by one step or 1% of its range.
Space switches the bracketed axis for numeric access. Backspace restores
both coordinates. Ctrl+C and Ctrl+V copy and paste an `x, y` pair.

`Values()` returns `(x, y)`. `SetValues(x, y)` clamps both coordinates
and calls `OnChange(x, y)` once if either changes. `ScalarValue()`,
`SetValue(v)` and `Bounds()` address the active axis, initially X.
