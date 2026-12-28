# Property Inspector

`propertyinspector.PropertyInspector` binds a slice of numeric fields.
Each field gets a permanent row with a label, editor, and keyframe control.
Keep the field slice stable after `Init()` and use the same object order in each `Values` slice.

**Mixed** shows that values differ. The number
shows the first object's value. Mixed fields open with blank input. Entering
any valid value, even the first object's value, applies it to every object.
Cancel a scrub to restore each object's original value and its linked values.
Click the dot beside a field to toggle `Keyed`.

::: example propertyinspector
:::

Drag **Width** onto **Height** to make both objects square. Each height follows
its own width. Click the linked label to detach it and keep the current values.

`Link(source, target)` rejects cycles and unequal selection sizes.
`Source(target)` returns the driving field index or `-1` when independent.
`Link(-1, target)` removes a link. `OnChange` receives the edited field index
after links propagate. Call `Refresh()` after external edits to update the
controls and linked values silently.

## Insert keyframes

Scrub the ruler to a frame, set Scale, then click the dot to store the value.
Scrub back to that frame to recall it. Click the dot again to remove the key.
The app owns the keys and uses `Refresh` when the playhead moves.

::: example propertyinspector alternate
:::
