# Screen modal

`screenmodal.ScreenModal` routes pointer input to a split or join preview.
The `screenmodal.Host` moves the preview in `PointerMove`, confirms it
in `Press`, and clears it in `Destroy`.

## Live example

Click **Move divider** and move the pointer left or right to preview the pane widths.
Click to keep the new widths or press **Escape** to restore the previous split.

::: example screen-modal
:::
