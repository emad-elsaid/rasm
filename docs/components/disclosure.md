# Disclosure

`disclosure.New(title, opt, children...)` groups widgets under a header
that toggles their visibility.

## Example

::: example disclosure
:::

The group starts open unless `Collapsed` is true. `OnToggle` receives the
**open** state, so expanding the group passes `true`. Use `IsCollapsed()`
to read the opposite state and `SetCollapsed(false)` to expand the group.
