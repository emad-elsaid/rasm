# Range Slider

`rangeslider.New(label, low, high, opt)` edits two endpoints on one track.
Click the track to move the nearest handle or drag a handle directly.
Handles stop at each other. Drag a coincident pair left to move the lower
handle or right to move the upper one.

## Choose a playback interval

::: example rangeslider
:::

`Min` and `Max` default to 0 and 1. A positive `Step` snaps pointer input
relative to `Min` and sets the keyboard increment. Without a step, dragging
is continuous and arrows move by 1% of the track.

Space switches the bracketed handle. Arrows and Ctrl+wheel adjust it;
Home and End move it to its limits. Backspace restores the initial pair.
Ctrl+C and Ctrl+V copy and paste a comma-separated pair.

`Values()` returns `(low, high)`. `SetValues(low, high)` clamps and sorts
the pair. `OnChange(low, high)` runs once per changed pair. `ScalarValue()`,
`SetValue(v)` and `Bounds()` address the active handle.
