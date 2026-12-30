# Dial

`dial.Dial` maps a number to a 270° clockwise sweep.
Click the face to pick an angle or drag around the center. The top of the
dial is the midpoint.

## Set a rotation

::: example dial
:::

`Vmin` and `Vmax` default to 0 and 1. Set `Step` to snap pointer input
relative to `Vmin` and set the keyboard increment. A zero step lets you
drag continuously. Arrows then move by 1 in integer mode or 1% of the range
otherwise. `Suffix` labels the unit.

Use arrows or Ctrl+wheel to adjust, Home and End to reach the limits,
and Backspace to reset. Ctrl+C copies the number and Ctrl+V accepts a
numeric expression.

`ScalarValue()` reads the value. `SetValue(v)` clamps it to the range.
`OnChange(value)` runs only when the value changes.
