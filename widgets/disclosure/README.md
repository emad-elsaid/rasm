# Disclosure

```go
details := disclosure.New("Details", disclosure.Opt{
    Collapsed: true,
    OnToggle: func(open bool) { fmt.Println(open) },
}, label.New("Build output", label.Opt{}))
```

Click the heading or press Space or Enter over it to toggle. Left closes and
Right opens over the heading. `SetCollapsed` changes visibility silently. The `Body` column retains
its children while closed; add new content with `details.Body.Add(child)`.
