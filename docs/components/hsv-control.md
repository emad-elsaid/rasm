# Color control {#hsv-control}

`hsvcontrol.HSVControl` edits hue, saturation, and value. Value controls brightness. Set `Mode` in
`hsvcontrol.HSVControl` to choose a wheel, square, or strip. Scrolling over any mode
changes brightness by 5 percentage points per notch.

Pass the same `hsvcontrol.Picker` to two controls to link them. Pair the wheel
with a value strip or the square with a hue strip, as in the
[color picker](/components/color-picker).

If you implement `SetHSV`, clamp saturation and value to the range 0–1.
Call `Invalidate` on each linked control after the color changes.

## Color wheel

The default mode is `hsvcontrol.Circle`. Drag around the wheel to change hue.
Move toward the center to lower saturation.

::: example hsv-circle
:::

## Value strip

Drag up to increase brightness or down toward black.

::: example value-strip
:::

## Saturation and value square

Drag right to increase saturation or up to increase brightness. The hue stays blue.

::: example hsv-square
:::

## Hue strip

Drag across the rainbow to change hue while keeping saturation and brightness fixed.

::: example hue-strip
:::

::: details Track and display hue, saturation, and value
<<< @/examples/example/hsv_color.go
:::
