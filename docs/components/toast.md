# Toast

Display a short notification in the layout. The timer starts on first display.
Click **×** or call `Dismiss()` to close it early.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Message` | `text.Text` | The inline label. |
| `Icon` | `icons.Icon` | The notification icon. Defaults to `icons.Info()`. |
| `Duration` | `time.Duration` | Zero uses five seconds. A negative duration keeps the toast open until dismissed. |
| `OnDismiss` | `func()` | Runs once after the toast closes, including on timeout. |

Call `Redraw()` after changing `Duration`. A running timer counts the time
that has already elapsed. Enabling a timer starts it on the next frame.

## Examples

### Confirm a save

Click **Save project** to show the confirmation again. `Show(message)` replaces
the text and restarts the timer even if the toast is still visible.

::: example toast
:::
