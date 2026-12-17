# How the pieces fit

For most apps, start at the top of this diagram and use only the first two
packages:

```text
your app
  ui/widgets constructors + ui containers
                │ builds
                ▼
          *kit.Node tree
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

The [to-do app](/guide/first-app) uses `ui.NewApp`, `ui.Row`, and constructors
from `ui/widgets`. Those helpers create nodes and a context for you.

## Which package should I use?

| If you want to… | Use |
|---|---|
| Build a normal application window | `ui` |
| Add buttons, fields, labels, views or editors | `ui/widgets`, `ui/views`, `ui/editors`, and other `ui/*` feature packages |
| Arrange children | `ui.Column`, `ui.Row`, `ui.Panel`, and related containers |
| Use a widget not wrapped by the `ui` facade | `kit` and its `kit/widgets/*` packages |
| Control input, layout, context or host behavior directly | `kit` |
| Draw pixels or implement a renderer | `gpu` |
| Use rectangles, color math or expression parsing | `core` |

Feature packages are explicit imports. For example, import `ui/widgets` to use
`widgets.Button`; importing `ui` alone does not import every widget family.
Browse the [component directory](/reference/components), or jump to
[Row](/components/row), [List View](/components/list-view), or
[Color Picker](/components/color-picker).

## What happens when the user clicks?

1. The host receives platform input and passes it to the context.
2. The context finds the node under the pointer and dispatches its event.
3. The widget callback runs on the app's event-loop goroutine.
4. Your callback updates Go state and/or changes nodes through typed property
   setters. Numeric `Node` values are `float64`, even for integer-mode fields.
5. The context lays out dirty nodes, draws damaged regions, and the host
   presents them.

This is why callback code can update a label directly, and why setter methods
such as `SetText` are the safe default for changes after construction.

## When to drop a layer

Start with `ui` and feature constructors. Move down to `kit` only when you need
more direct control or a class the facade does not expose. Use `gpu` when you
need raster primitives, a custom sink, or a renderer backend. Lower layers give
you control, but also mean you manage more of the setup and lifecycle yourself.

`kit.Context` is single-goroutine: do not mutate one app's tree from a different
goroutine. The app's event loop already gives callbacks a safe place to update
it.

## Further reading

- [Mental Model](/guide/mental-model) — node tree, context, frame pipeline
- [Raw kit and gpu](/guide/raw-kit) — manual context, custom drawing and sinks
- [Architecture](/guide/architecture) — package boundaries and implementation
  details for contributors
