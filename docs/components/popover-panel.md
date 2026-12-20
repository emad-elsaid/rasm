# Popover Panel

`popoverpanel.New` temporarily borrows a body from its owner. Closing the
popup restores the body's original parent. For a button that manages this
automatically, use [Popover](/components/popover).

```go
func openPanel(ctx *rasm.Context, owner *rasm.Base) {
    if len(owner.Kids) > 0 {
        ctx.OpenPopup(popoverpanel.New(owner, owner.Kids[0]), owner, nil)
    }
}
```

## Live example

Click the button to open the panel, then click outside it to dismiss it.

::: example popover
:::
