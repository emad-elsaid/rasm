# Tooltip

Set `Tooltip` to a widget to show it after half a second. Use `tooltip.Text("Save")` for a simple hint. A newline separates the heading from muted details.

Hover over **Save** to see a column with an icon, a bold label, and a shortcut.

::: example tooltip
:::

Call `node.SetTooltip(tooltip.Text("Save again"))` to replace the hint or `node.SetTooltip(nil)` to remove it.
Use `tooltip.New(content)` to preview a hint in a layout.

Give each hint a detached widget. The control borrows it while the hint is visible and returns it on dismissal. The caller owns its resources.
The content uses the window's image cache. To change the text in a visible hint, call `SetText` on its [text widget](/components/text).

Tooltips and standalone previews pass pointer input through to the underlying controls. Use a [popover](/components/popover) for interactive content.
