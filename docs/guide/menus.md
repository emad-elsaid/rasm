# Menus and Popovers

Component references and runnable examples:

- [Menu bar](/components/menu-bar)
- [Menu button](/components/menu-button)
- [MenuShow](/components/menu-show)
- [PieMenuShow](/components/pie-menu-show)
- [Popover](/components/popover)
- [Menu separator](/components/menu-separator)
- [Context menu](/components/context-menu)

The `kit/widgets/menus` package builds popup items and wires callbacks. A `MenuItem`
can set `Text`, `Icon`, `Shortcut`, `Description`, `Checked`, `Disabled`,
`Sub`, `OnClick`, `Data`, or `Ref`. `Checked` is a `*bool`: nil omits the
checkbox. `Data` is passed to an owner's `PopupPick`; `Ref` is delivered as
an `EV_CALL` payload when `OnClick` is nil. `Text: "-"` is equivalent to
`MenuSeparator()`. Plain popup items can use the `MenuShow` `OnPick` fallback.

For context menus, the component's own `ContextItems` hook takes precedence
where available. Custom nodes can handle a secondary-button `Press` event and
call `MenuShow` at the pointer position.
