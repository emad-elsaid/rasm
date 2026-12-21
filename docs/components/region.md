# Region

A region is an area child such as a header, toolbar, sidebar, footer,
or the main `window` body. `AreaRegionOf` retrieves one by name.
Each area accepts only one region of each type.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Region` | `string` | Names: header, toolbar, sidebar, footer, window. |
| `Side` | `string` | Placement: `top`, `bottom`, `left`, `right`, or `float`. |
| `Size` | `*int` | Initial region size. |
| `Hidden` | `bool` | Initially hide the region. |
| `Overlap` | `*bool` | Set whether the region overlaps the window. |
| `Hotkey` | `string` | Hotkey associated with the region. |
| `Resizable` | `*bool` | Control whether users can resize the region. |
| `MaxSize` | `*int` | Maximum region size. |
| `OnResize` | `func(int, bool)` | Called with size and hidden state. |

Use `screen.ApplyRegion(child, screen.RegionOpts{...})` for each region passed to `area.New`. Pointer options distinguish an unset value from false or zero.

## Examples

### Right sidebar

A resizable sidebar sits beside the area's main window region.

::: example region
:::

### Left sidebar

The alternate moves the sidebar to the left and gives it more width.

::: example region alternate
:::
