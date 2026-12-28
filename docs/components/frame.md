# Frame

`frame.Frame` groups children for pack, grid, or place layout. Call `parent.SetChildLayout(child, frame.Item{...})` after adding the child. The call returns `false` for an unknown manager or a child of another parent. Removing the child clears its layout rules. With grid
geometry, `SetGridWeight` assigns extra space and a minimum size to a track.

Use `BackgroundColor` to fill a frame without a heading. Frames with a heading
use the theme's panel colors.

::: example frame
:::

Pass `1` for columns or `0` for rows as the first argument. This example
gives the first column a minimum width of 120 pixels.

## Static panels

Set `CachePaint: true` on a frame with static content to reuse its drawing
when another widget triggers a repaint. Rasm can skip drawing callbacks for
the frame's children. Keep animations, live images, and callbacks with side effects
outside cached frames. Call `Redraw()` on the frame after editing fields
directly.

Software rendering stores the pixels before and after drawing. Native
renderers can replay drawing commands. If the clip changes or the renderer
can't reuse the drawing, the frame draws its children as usual.
