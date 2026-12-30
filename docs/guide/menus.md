# Menus and popovers

Component references and runnable examples:

- [Menu bar](/components/menu-bar)
- [Menu button](/components/menu-button)
- [Popup menu](/components/menu-show)
- [Pie menu](/components/pie-menu-show)
- [Popover](/components/popover)
- [Menu separator](/components/menu-separator)
- [Context menu](/components/context-menu)

The `widgets/menu` package builds popup items and wires callbacks. A `menu.Item`
can set `Text`, `Icon`, `Shortcut`, `Description`, `Checked`, `Disabled`,
`Sub`, `OnClick`, `Data`, or `Ref`. `Checked` is a `*bool`: nil omits the
checkbox. The owner's `PopupPick` receives `Data`. When `OnClick` is nil,
the menu sends `Ref` as the `EV_CALL` payload. `Text: "-"` is equivalent to
`menu.Separator()`.

Set `Items` on a fresh `menu.Menu` and call `Open(ctx, owner)` to anchor it
below a widget. For plain items, the menu calls its current `OnPick` callback
with the leaf label, even when you select a nested action from search results.

For context menus, the component's own `ContextItems` hook takes precedence
where available. Custom nodes can handle a secondary-button `Press` event and
call `OpenAt(ctx, owner, x, y)` at the pointer position.

## Command palette

`menu.OpenPalette` lists leaf actions by their full menu paths. Type to filter
with fuzzy search, use the arrow keys to move, and press Enter to run the
highlighted action. Setting `Disabled` on a parent menu blocks all its descendants.
The palette receives keystrokes while open without moving the editor's focus.
Reuse a `menu.RecentSearches` value to rank recent choices first for short
queries. Pass the same pointer to `menu.Menu.History`
to share choices with other menus. Pass `nil` for a private history.

Use a root key handler when the shortcut should also work during text entry:

```go
a.Ctx.Root().SetEvents(true)
var recent menu.RecentSearches
openPalette := func(_ rasm.Widget, _, key string, mods int) {
    if input.Matches("ctrl+shift+p", mods, key) {
        a.Ctx.KeyTaken()
        menu.OpenPalette(a.Ctx, []menu.Item{
            {Text: "New document", OnClick: newDocument},
            {Text: "Save document", OnClick: saveDocument},
        }, &recent)
    }
}
rasm.On(a.Ctx.Root(), rasm.Handlers{Key: openPalette})
```
