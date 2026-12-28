# Flex

Use `flex.Flex` to arrange children in a row or column. By default, children
keep their natural width and occupy one row. Set `Wrap: flex.Wrap` to start
a new line when the next child doesn't fit.

## Wrap a group of controls

Each light has a label, a power slider, and a checkbox. Drag a slider or
turn shadows on and off. Each group starts at 160 pixels wide. Groups on
the same line share the remaining width. Resize the window to see them wrap.

::: example flex
:::

## Size individual children

Set `Widget` on each `flex.Item` to declare children and their layout rules
together. Leave `Content` empty in this case. Each item supplies its own
rules, even when all its sizing fields are zero.

You can also list children in `Content` and pass rules in the same order
in `Items` without setting `Widget`. Children without a rule use `DefaultItem`.
Call `SetItem` to change a rule. Moving a child preserves its rule.
Removing a child clears it.

| Setting | Effect |
|---|---|
| `Basis: 0` | Start at the child's natural size. |
| `Basis: flex.ZeroBasis` | Start at zero pixels. |
| `Grow` | Share extra space in proportion to this value. |
| `Shrink` | Give up space in proportion to this value and the starting size. |
| `MinWidth`, `MaxWidth`, `MinHeight`, `MaxHeight` | Limit the size in pixels. A zero maximum means no upper limit. |
| `Margin` | Add space around this child with `flex.Insets`. |

Use `flex.Portion(1)` to start at zero and grow with a factor of one.
For example, `flex.Portion(2)` and `flex.Portion(1)` divide space in a 2:1 ratio.
To keep a label at its natural width and let a field take the rest, set
`Grow` on the field alone:

::: example layout
:::

## Align children and lines

`Direction` sets the main axis. Choose `flex.Row`, `flex.Column`,
`flex.RowReverse` or `flex.ColumnReverse`. `Justify` distributes space along
that axis. `AlignItems` positions children across it. Set `AlignSelf` on
one child to override `AlignItems`.

Use `AlignContent` to position wrapped lines. `Spacing` sets the spacing in
pixels between children and lines. Leave it unset for theme spacing or
use `flex.NoGap` to remove the gaps. `Insets` adds space inside the container.

See [Row](/components/row) for equal widths and [Column](/components/column)
for a vertical stack with natural heights.
