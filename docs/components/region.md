# Region

A region is an area child such as a header, toolbar, sidebar, footer,
or the main `window` body. `view.RegionByName` retrieves one by name.
Each area accepts only one region of each type.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Content` | `rasm.Widget` | Child widget for this region. |
| `Type` | `int` | Region type, such as `area.RgnUI` for a sidebar or `area.RgnTools` for a toolbar. |
| `Alignment` | `int` | Placement, such as `area.RgnAlignLeft`. Zero uses the default side for the type. |
| `Size` | `int` | Width or height in unscaled pixels. Zero uses the preferred size. |
| `Hidden` | `bool` | Hide the region. |
| `NoOverlap` | `bool` | Reserve space instead of drawing over the main view. |
| `Hotkey` | `string` | Keyboard shortcut to show or hide the region. |
| `Fixed` | `bool` | Prevent users from resizing the region. |
| `MaxSize` | `int` | Resize limit in unscaled pixels. Zero means no limit. |
| `OnResize` | `func(int, bool)` | Receive the size and hidden state after a change. If the child has a `rasm.Handlers.Resize` callback, it runs instead. |

Set `Area.Regions` before initialization or call `view.AddRegion(region)` later.
The area keeps the supplied pointer and updates the region as users resize it.
By default, the area treats a header as `area.RgnHeader`, a sidebar as
`area.RgnUI`, and other widgets as `area.RgnWindow`.
`area.RegionOf(node)` returns a snapshot of an auxiliary region or `nil` for the main view.

## Examples

### Right sidebar

A resizable sidebar sits beside the area's main window region.

::: example region
:::

### Left sidebar

The alternate moves the sidebar to the left and gives it more width.

::: example region alternate
:::
