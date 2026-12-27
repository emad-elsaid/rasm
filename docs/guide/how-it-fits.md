# How the pieces fit

For most apps, start at the top of this diagram and import the packages you use:

```text
your app
  widgets/*
                │ builds
                ▼
          rasm.Widget tree
                │ owned by
                ▼
           rasm.Context
       layout · input · redraw
                │ draws into
                ▼
           gpu.Raster
                │ shown by
                ▼
        host window
```

The [to-do app](/guide/first-app) uses `(*app.App).NewWindow`, `row.Row`, and constructors
from `widgets/button`. Those helpers create nodes and a context for you.

## Choose a package {#which-package-should-i-use}

| Task | Package or constructor |
|---|---|
| Build an app window | `app` |
| Add buttons, fields, labels, views, or editors | `widgets/button`, `widgets/list`, `widgets/colorramp`, and other `widgets/*` packages |
| Arrange children | `column.Column`, `row.Row`, `panel.Panel`, and related containers |
| Control input, layout, context, or host behavior directly | `rasm` |
| Draw pixels or implement a renderer | `gpu` |
| Work with rectangles and colors | `rasm` |
| Evaluate numeric input | `number.EvalNumber` in `widgets/number` |

Browse the [component directory](/reference/components), or jump to
[Row](/components/row), [List View](/components/list-view), or
[Color Picker](/components/color-picker).

## What happens when the user clicks?

1. The host receives platform input and passes it to the context.
2. The context finds the node under the pointer and dispatches its event.
3. The widget callback runs on the app's event-loop goroutine.
4. Your callback can update Go state, change nodes through typed property
   setters, or do both. Numeric `Base` values use `float64`, even for integer-mode fields.
5. The context lays out dirty nodes, draws damaged regions, and the host
   presents them.

This is why callback code can update a label directly, and why setter methods
such as `SetText` are the safe default for changes after construction.

## When to drop a layer

Use `rasm.NewContext` directly for headless rendering or a custom host.
Use `gpu` for raster primitives, a custom sink, or a renderer backend.
