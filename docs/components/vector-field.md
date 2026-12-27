# Vector field

`vectorfield.VectorField` creates a numeric field for each component of a vector.
`Axes` supplies the labels, defaulting to `XYZW`. The change callback receives
the whole vector.

Set `Tooltip` to show the same hint on each axis. Call `SetTooltip` to
update all axes at once.

Hover over a component and press `Ctrl+Alt+C` to copy the vector or
`Ctrl+Alt+V` to paste it. Copy preserves the full precision of each value.
Paste accepts only finite numbers and requires the same number of components.
One undo restores all components.

::: example vector-field
:::
