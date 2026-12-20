# Streaming chat

Run `go run ./docs/examples/chat` from the repository root. The provider runs
locally and generates sample responses. No account or network access is needed.

| Action | Result |
| --- | --- |
| Enter | Send the current prompt |
| Shift+Enter | Insert a line break |
| `/` then Tab | Complete a command at the caret |
| `/table` | Stream a Markdown table |
| `/long` | Stream enough paragraphs to scroll through |
| Stop | Keep the partial response and cancel generation |
| Ctrl+Shift+P | Search commands, load older messages or jump to the end |

## Who owns what?

The application owns the message history. The virtual list builds widgets
for the visible range. A prompt uses literal rich text so asterisks and
backticks stay visible. Responses use Markdown. The simulated provider puts
blank lines only between independent blocks. This lets the demo refresh the
last block without reparsing prior paragraphs. For a real provider, use its
block boundaries or keep the entire response in one row: blank lines can
occur inside fenced code and lists.

Selecting text in the block being written pauses delivery so the selection
stays available for copying. Press Escape or click elsewhere to resume.

Try **Load 10,000 older messages** while a `/long` response is arriving.
Scroll up to read history, then choose **Jump to latest** to resume following
the end. Prepending updates the model before calling `Prepend` so the list
can preserve the row under the viewport.

The worker in `docs/examples/chat/stream.go` receives only a string and two
channels. It never reads a widget or the window. Its bounded token channel
limits buffering if the UI falls behind. The UI loop reads up to one channel
capacity per callback, then yields to input and rendering. An empty channel
means “nothing yet”; a closed, drained channel means “finished”.

The application stops the active stream before closing the window. The stop
signal interrupts both the simulated provider's wait and a blocked send.

## Adding attachments

To collect attachments in an application, configure the prompt's callbacks.
Image paste takes precedence over text when the host provides image data.
The file callback receives paths, leaving the choice of when to read the
files to the application.

| Host | Image paste | Local file drop |
|---|---|---|
| Wayland | PNG, JPEG, WebP, GIF | Local file URIs when the application has no custom drag handler |
| X11 | PNG | Unavailable |
| Windows | Registered PNG format | `WM_DROPFILES` |
| macOS, Android, browser | Unavailable | Unavailable |

```go
var images []rasm.ClipboardImage
var files []string
prompt := textarea.New("", textarea.Opt{
    OnPasteImage: func(img rasm.ClipboardImage) { images = append(images, img) },
    OnDropFiles: func(paths []string) { files = append(files, paths...) },
})
```

## Showing tool output

Use `logview` for complete log records, `diffview` for unified patch text and
`disclosure` to keep related output together. Update these widgets on the same
UI loop as the transcript.

```go
output := logview.New(logview.Opt{Rows: 4})
output.Append("Checking workspace", "\x1b[32mReady\x1b[0m")
patch := "--- a/main.go\n+++ b/main.go\n@@ -1 +1 @@\n-var n = 1\n+var n = 2\n"
review := diffview.New(patch, diffview.Opt{Mode: diffview.SideBySide})
details := disclosure.New("Proposed edit", disclosure.Opt{}, output, review)
```

Use [Code View](/components/code-view) for a read-only listing and
[Code Editor](/components/code-editor) when the user needs to edit the source.
