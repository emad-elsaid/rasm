# Markdown

`markdown.Markdown` displays formatted text, tables, links, and
fenced code blocks.

## Example

::: example markdown
:::

`LineNumbers` and `MaxCodeLines` apply to embedded [Code View](/components/code-view)
blocks. Set `MaxCodeLines` to zero for the default limit of 12 lines.
`OnLink` receives the destination when you release the pointer over a link.
You can replace or clear the handler without a redraw.

See [Streaming chat](/guide/chat) for an example of updating a response as
new text arrives.

```go
doc := rasm.Init(&markdown.Markdown{
    Source: source, OnLink: showDestination,
    LineNumbers: true, MaxCodeLines: 8,
})
viewport := rasm.Init(&scroll.Scroll{Content: doc, Height: 320})
```

Use `doc.SetSource(next)` on the UI goroutine to replace the document.
To batch changes, assign `Source`, `LineNumbers`, or `MaxCodeLines`, then
call `doc.Redraw()`. If the source stays the same, the document keeps
its paragraphs, selections, and code blocks.

The document wraps to its assigned width. Use `scroll.Scroll` for a bounded
viewport. Each paragraph or table cell has its own text selection.

Goldmark parses headings, emphasis, inline code, links, lists, task markers,
quotes, thematic breaks, pipe tables, and fenced or indented code. Code blocks
use `codeview` and take the lexer name from the fence. Images display their
alt text.
