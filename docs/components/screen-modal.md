# Screen Modal

`screenmodal.New` routes pointer input to a split or join preview.
The `screenmodal.Host` moves the preview in `PointerMove`, confirms it
in `Press`, and clears it in `Destroy`.

```go
func startPreview(ctx *rasm.Context, host screenmodal.Host) {
    ctx.BeginModal(screenmodal.New(host))
}
```

## Live example

Right-click the divider and choose a split or join operation to preview the change.

::: example screen
:::
