# Menus and popovers

Component references and runnable examples:

- [Menu bar](/components/menu-bar)
- [Menu button](/components/menu-button)
- [MenuShow](/components/menu-show)
- [PieMenuShow](/components/pie-menu-show)
- [Popover](/components/popover)
- [Menu separator](/components/menu-separator)
- [Context menu](/components/context-menu)

The `widgets/menu` package builds popup items and wires callbacks. A `MenuItem`
can set `Text`, `Icon`, `Shortcut`, `Description`, `Checked`, `Disabled`,
`Sub`, `OnClick`, `Data`, or `Ref`. `Checked` is a `*bool`: nil omits the
checkbox. The owner's `PopupPick` receives `Data`. When `OnClick` is nil,
the menu sends `Ref` as the `EV_CALL` payload. `Text: "-"` is equivalent to
`MenuSeparator()`. Plain popup items can use the `MenuShow` `OnPick` fallback.

For context menus, the component's own `ContextItems` hook takes precedence
where available. Custom nodes can handle a secondary-button `Press` event and
call `MenuShow` at the pointer position.

## Command palette

`menu.OpenPalette` lists leaf actions by their full menu paths. Type to filter
with fuzzy search, use the arrow keys to move, and press Enter to run the
highlighted action. Setting `Disabled` on a parent menu blocks all its descendants.
The palette receives keystrokes while open without moving the editor's focus.
Use a root key handler when the shortcut should also work during text entry:

```go
a.Root.SetEvents(true)
openPalette := func(_ rasm.Widget, _, key string, mods int) {
    if rasm.ComboMatches("ctrl+shift+p", mods, key) {
        a.Ctx.KeyTaken()
        menu.OpenPalette(a.Ctx, []menu.MenuItem{
            {Text: "New document", OnClick: newDocument},
            {Text: "Save document", OnClick: saveDocument},
        })
    }
}
rasm.On(a.Root, rasm.Handlers{Key: openPalette})
```
