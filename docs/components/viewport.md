# Viewport

`viewport.New` embeds a scene rendered by a `gpu.RenderFunc`. The viewport
retains its output between frames. When only the scene changes, call
`InvalidateContent()` and then `Invalidate()` to repaint without layout.

```go
func preview(render gpu.RenderFunc) *viewport.Viewport {
    return viewport.New(viewport.Opt{Render: render})
}
```

Use `Fallback` to draw an alternative when rendering fails and `Close` to
release scene resources.

## Live example

Drag in the viewport to orbit the model. This example needs WebGL.

<ExamplePlayer name="viewport" />
