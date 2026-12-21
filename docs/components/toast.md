# Toast

Display a short notification in the layout. The timer starts on first display.
Click **×** or call `Dismiss()` to close it early.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `message` | `string` | Notification text. |
| `Icon` | `icons.Icon` | Leading icon. Defaults to `icons.Info()`. |
| `Duration` | `time.Duration` | Zero uses five seconds. A negative duration keeps the toast open until dismissed. |
| `OnDismiss` | `func()` | Runs once after the toast closes, including on timeout. |
| `Opt` | `rasm.Opt` | Shared sizing, visibility, input, and motion options. |

## Examples

### Confirm a save

Click **Save project** to show the confirmation again. `Show(message)` replaces
the text and restarts the timer even if the toast is still visible.

::: example toast
:::
