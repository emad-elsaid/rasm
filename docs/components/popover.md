# Popover

Button that opens a panel containing ordinary child components.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `popover.New(text, opt, children...)` | `string, popover.Opt, ...rasm.Widget` | Creates the button and adds children to its body. |
| `Icon` | `*icons.Icon` | Optional icon. |
| `Opt` | `rasm.Opt` | Supports `Desc`, `Weight`, `Fixed`, `Fill`, `Disabled`, `Hidden`, `Events`, `ViewEvents`, `Initial`, `Animate`, and `Transition`. |
| `popover.Body(popover)` | `*column.Column` | Returns the body node, or nil if unavailable. |

## Examples

### Settings popover

Opens settings with a checkbox and descriptive label.

::: example popover
:::

### Display popover

Uses a different icon and exposes display-oriented controls.

::: example popover alternate
:::
