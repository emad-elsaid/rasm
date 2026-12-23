# Autocomplete

`autocomplete.New(value, opt)` adds mention and command suggestions to a
[Text Area](/components/text-area).

## Example

Type `/` to see the available commands, then `h` to narrow the list to `help` and `history`.

::: example autocomplete
:::

`Suggest` runs synchronously. Return names without the `@` or `/` prefix.
`OnPick(trigger, name)` runs after insertion and change notification.
Use the embedded `textarea.Opt` to configure the multiline field.

See [Streaming chat](/guide/chat) for a prompt that handles both triggers.

```go
editor := textarea.Opt{Rows: 3, OnSubmit: send}
prompt := autocomplete.New("", autocomplete.Opt{
    Opt: editor,
    Suggest: func(trigger rune, query string) []string {
        if trigger == '@' {
            return matchingUsers(query)
        }
        return matchingCommands(query)
    },
})
```

When a token starts with `@` or `/`, the provider receives the text between
the trigger and the caret. Up and Down move the highlight. Tab, Return, or
a click replaces the prefix with the trigger, chosen name, and a space.
Escape dismisses the menu.
Call `prompt.Suggest()` to refresh after a programmatic edit.

`CaretRect()` returns window pixels before clipping. It accounts for wrapping,
scrolling, and text composition. With `OnSubmit` set, plain Return submits and
Shift+Return inserts a newline. Set `SubmitMods: input.Ctrl` to submit with
Ctrl+Return instead. Submission leaves clearing the field to the callback.

## Optional attachments

`textarea.Opt.OnDropFiles` receives paths over the editor. `OnPasteImage`
receives encoded `rasm.ClipboardImage` bytes on Ctrl+V. Image-capable hosts
try native text next. If neither read succeeds, the selection stays intact.
Text-only hosts retain the local clipboard fallback. Hosts can implement `rasm.ImageClipboard` and
deliver drops through `ctx.DropFiles(x, y, paths)` in window pixels.

| Host | Native file drop | Image clipboard read |
| --- | --- | --- |
| Wayland | Local `file:` URIs unless `SetDragHandler` overrides routing | `PNG`, `JPEG`, `WebP`, `GIF` |
| X11 | — | `PNG`, including incremental transfers |
| Win32 | `WM_DROPFILES` | Registered `PNG` format |

The callbacks receive untrusted data. The editor doesn't open files or
decode images.
