# Frame

`frame.Frame` groups children for pack, grid, or place layout. Call `parent.SetChildLayout(child, frame.Item{...})` after adding the child. The call returns `false` for an unknown manager or a child of another parent. Removing the child clears its layout rules. With grid
geometry, `SetGridWeight` assigns extra space and a minimum size to a track.

::: example frame
:::

Pass `1` for columns or `0` for rows as the first argument. This example
gives the first column a minimum width of 120 pixels.
