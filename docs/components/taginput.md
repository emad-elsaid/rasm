# `TagInput`

Type a tag and press Enter or click **+** to add it. Click a chip to remove
it, or press Backspace in an empty editor to remove the last chip. Chips wrap
when space runs out.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `tags` | `[]string` | Initial tags in display order. The widget trims whitespace and removes empty tags and exact duplicates. |
| `Placeholder` | `string` | Hint in the empty editor. Defaults to “Add tag”. |
| `OnChange` | `func([]string)` | Receives a copy of the tags after each successful addition or removal. |
| `Opt` | `rasm.Opt` | Shared sizing, visibility, input, and motion options. |

`Tags()` returns a copy. `AddTag` and `RemoveTag` report whether the list changed.

## Examples

### Edit project tags

Add a new tag or remove one of the two initial tags.

::: example taginput
:::
