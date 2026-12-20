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
