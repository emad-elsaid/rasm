# `row.Row`

A row divides available width equally by default. Set `Items` to give
children different proportions or keep a child at its natural width.

Use [Flex](/components/flex) to wrap children onto another line.

## Row attributes

| Attribute | Type | Description |
|---|---|---|
| `Content` | `[]rasm.Widget` | Children in display order. |
| `Items` | `[]flex.Item` | Layout rules in child order. |
| `Align` | `bool` | Joins children into one aligned block. |
| `Spacing` | `int` | Gap in pixels. Zero uses the default gap. Use `flex.NoGap` for no gap. |
| `Padding` | `int` | Inner padding in pixels. |

## Fixed children

Use `InitFixed` to group fields of an enclosing widget in a permanent row.
The row calls the accessor only for valid indices. Return the same widget
address for each index throughout the row's lifetime.

```go
w.toolbar.InitFixed(2, func(i int) rasm.Widget {
    return [...]rasm.Widget{&w.save, &w.cancel}[i]
})
```

Other containers can't move these controls. A dynamic row uses `Content`
and `Init()` instead.

## Examples

### Default horizontal row

Two labels occupy adjacent row positions.

::: example row
:::

### Fixed label and custom gap

The label keeps natural width and the row adds a visible gap.

::: example row alternate
:::
