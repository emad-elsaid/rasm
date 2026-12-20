# Dial

`dial.New(label, value, opt)` maps a number to a 270° clockwise sweep.
Click the face to pick an angle or drag around the center. The top of the
dial is the midpoint.

## Set a rotation

::: example dial
:::

`Min` and `Max` default to 0 and 1. Set `Step` to snap pointer input
relative to `Min` and set the keyboard increment. Without a step, dragging
is continuous and arrows move by 1% of the range. `Suffix` labels the unit.

Use arrows or Ctrl+wheel to adjust, Home and End to reach the limits,
and Backspace to reset. Ctrl+C copies the number and Ctrl+V accepts a
numeric expression.

`ScalarValue()` reads the value. `SetValue(v)` clamps it to the range.
`OnChange(value)` runs only when the value changes.
