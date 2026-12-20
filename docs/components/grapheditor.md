# Graph editor

Use `kit/widgets/grapheditor` to edit an animation channel or an open Bézier
path. Drag a square to move a key with its handles. Drag a circle to adjust
one tangent. Shift-drag a key to pull out its incoming handle or Ctrl-drag
for the outgoing handle, even when the handle starts at the key.

## Animation curve

Time increases to the right and value increases upward. `SetKeys` copies and
sorts keys by time. Dragging cannot move a key past its neighbors. `Snap`
rounds key and handle positions to whole frames and 0.05 value increments
in this example. Leave either step at zero for continuous motion.

::: example grapheditor
:::

## Bézier path

Set `Path` to preserve input order and let segments double back. Use `Time`
as x and `Value` as y. Drag empty space to pan or scroll to zoom around the
pointer in either mode.

::: example grapheditor alternate
:::

`In` and `Out` are offsets from the key. `Segment(i)` returns the four
absolute control points from key `i` to `i+1`. In graph mode it limits
handle times to that segment without rewriting the offsets. `OnChange`
reports each changed key during a drag; `Keys()` returns a detached snapshot.

`SetView` takes lower-left and upper-right points. After layout, `Position`
maps a point to window pixels and `At` converts pixels back to graph units.

Run `go run ./docs/examples/grapheditor` for the curve or
`BUI_EXAMPLE_VARIANT=alternate go run ./docs/examples/grapheditor` for the path.
