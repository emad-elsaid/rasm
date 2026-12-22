# Disclosure

`disclosure.New(title, opt, children...)` groups widgets under a header
that toggles their visibility.

## Example

::: example disclosure
:::

The group starts open unless `Collapsed` is true. `OnToggle` receives the
**open** state, so expanding the group passes `true`. Use `IsCollapsed()`
to read the opposite state and `SetCollapsed(false)` to expand the group.

```go
details := disclosure.New("Details", disclosure.Opt{
    Collapsed: true,
    OnToggle: func(open bool) { fmt.Println(open) },
}, label.New("Build output", label.Opt{}))
```

Click the heading or press Space or Enter over it to toggle. Left closes and
Right opens over the heading. `SetCollapsed` changes visibility silently. The `Body` column retains
its children while closed. Add new content with `details.Body.Add(child)`.
