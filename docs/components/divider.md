# Divider

Use a [split](/components/split) to resize two panes. Use `divider.Divider` when your layout needs to handle the drag itself.

`OnPress` records the starting position. `OnDrag` receives the horizontal distance in pixels from that position. Canceling a drag sends zero. Double-clicking calls `OnReset` before the next drag starts.

Drag the handle to see the distance. Double-click it to reset the counter.

::: example divider
:::
