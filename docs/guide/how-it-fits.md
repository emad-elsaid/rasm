# How the pieces fit

For most apps, start at the top of this diagram and import the packages you use:

```text
your app
  kit/widgets/* + kit containers
                │ builds
                ▼
          kit.Widget tree
                │ owned by
                ▼
           kit.Context
       layout · input · redraw
                │ draws into
                ▼
           gpu.Raster
                │ shown by
                ▼
        kit/host window
```

The [to-do app](/guide/first-app) uses `app.NewApp`, `kit.NewRow`, and constructors
from `kit/widgets/controls`. Those helpers create nodes and a context for you.

## Which package should I use?

| If you want to… | Use |
|---|---|
| Build a normal application window | `kit/app` |
| Add buttons, fields, labels, views or editors | `kit/widgets/controls`, `kit/widgets/lists`, `kit/templates`, and other `kit/widgets/*` feature packages |
| Arrange children | `kit.NewColumn`, `kit.NewRow`, `panel.NewPanel`, and related containers |
| Control input, layout, context or host behavior directly | `kit` |
| Draw pixels or implement a renderer | `gpu` |
| Use rectangles, color math or expression parsing | `core` |

Browse the [component directory](/reference/components), or jump to
[Row](/components/row), [List View](/components/list-view), or
[Color Picker](/components/color-picker).

## What happens when the user clicks?

1. The host receives platform input and passes it to the context.
2. The context finds the node under the pointer and dispatches its event.
3. The widget callback runs on the app's event-loop goroutine.
4. Your callback updates Go state and/or changes nodes through typed property
   setters. Numeric `Base` values are `float64`, even for integer-mode fields.
5. The context lays out dirty nodes, draws damaged regions, and the host
   presents them.

This is why callback code can update a label directly, and why setter methods
such as `SetText` are the safe default for changes after construction.

## When to drop a layer

Use `kit.NewContext` directly for headless rendering or a custom host.
Use `gpu` for raster primitives, a custom sink or a renderer backend.
