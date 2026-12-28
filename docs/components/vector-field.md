# Vector field

Use `vectorfield.VectorField` to edit linked numbers. Supply one `number.Number`
per axis in `Fields`. Set `Title.String` to show a heading for the group.

Set each field's `Label`, bounds, `Precision`, and `Suffix` directly.
Unnamed axes use `X`, `Y`, `Z`, `W`, then the zero-based index.
Call `SetTooltip` to give all axes the same hint.

When you edit an axis, its `OnChange` runs before the vector's `OnChange`.
`SetEvents` and `SetViewEvents` affect only the vector. Call them on an axis to receive its events.
`SetEnabled(true)` restores input only on axes that accepted it before you called `SetEnabled(false)`.

After `Init`, keep the slice length, order, and field addresses fixed.
Use `SetValues` to update several axes and call `OnChange` once with the whole vector.
Use `SetValuesSilent` to skip the callback. Both operations preserve each field's reset value.

Hover over a component and press `Ctrl+Alt+C` to copy the vector or
`Ctrl+Alt+V` to paste it. Copy preserves the full precision of each value.
Paste accepts only finite numbers and requires the same number of components.
One undo restores all components.

::: example vector-field
:::
