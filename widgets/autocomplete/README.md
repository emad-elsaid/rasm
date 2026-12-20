# Completing mentions and commands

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

The synchronous provider receives the text between `@` or `/` and the caret
when the trigger starts a whitespace-delimited token. Return bare names in
display order. Up and Down move the highlight. Tab, Return or a click replaces
the prefix with the trigger, chosen name and a space. Escape dismisses the menu.
Call `prompt.Suggest()` to refresh after a programmatic edit.

`CaretRect()` returns window pixels before clipping, accounting for wrapping,
scrolling and IME preedit. With `OnSubmit` set, plain Return submits and
Shift+Return inserts a newline. Set `SubmitMods: rasm.Ctrl` to submit with
Ctrl+Return instead. Submission leaves clearing the field to the callback.

## Optional attachments

`textarea.Opt.OnDropFiles` receives paths over the editor. `OnPasteImage`
receives encoded `rasm.ClipboardImage` bytes on Ctrl+V. Image-capable hosts
try native text next; if neither read succeeds, the selection stays intact.
Text-only hosts retain the local clipboard fallback. Hosts can implement `rasm.ImageClipboard` and
deliver drops through `ctx.DropFiles(x, y, paths)` in window pixels.

| Host | Native file drop | Image clipboard read |
| --- | --- | --- |
| Wayland | Local `file:` URIs unless `SetDragHandler` overrides routing | PNG, JPEG, WebP, GIF |
| X11 | — | PNG, including INCR transfers |
| Win32 | `WM_DROPFILES` | Registered `PNG` format |

The callbacks receive untrusted data. The editor does not open files or
decode images.
