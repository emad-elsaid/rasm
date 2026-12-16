# Popover

Button that opens a panel containing ordinary child components.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Popover(text, opts, children...)` | `string, PopoverOpts, ...*kit.Node` | Creates the button and adds children to its body. |
| `Icon` | `string` | Optional icon name. |
| `Opts` | `core.Opts` | Supports `Desc`, `Weight`, `Fixed`, `Fill`, `Disabled`, `Hidden`, `Events`, `ViewEvents`, `Initial`, `Animate`, and `Transition`. |
| `PopoverBody(popover)` | `*kit.Node` | Returns the body node, or nil if unavailable. |

## Examples

### Settings popover

Opens settings with a checkbox and descriptive label.

::: example popover
:::

### Display popover

Uses a different icon and exposes display-oriented controls.

::: example popover alternate
:::
