# Markdown

`markdown.New(source, opt)` displays formatted text, tables, links, and
fenced code blocks.

## Example

::: example markdown
:::

`LineNumbers` and `MaxCodeLines` apply to embedded [Code View](/components/code-view)
blocks. `OnLink` receives the destination so the application can decide how
to open it.

See [Streaming chat](/guide/chat) for an example of updating a response as
new text arrives.
