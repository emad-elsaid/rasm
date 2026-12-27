# Audio waveform

`waveform.Waveform` copies one channel of pulse-code
modulation samples from a `[]float32` slice. Each pixel column shows its
minimum and maximum, so short peaks remain visible when zoomed out.
At sample-level zoom the trace interpolates between
samples. Values clip to `[-1, 1]`. NaN becomes silence.

Pass the initial channel in `Samples`. `Init` copies the samples and clears that field.
Call `SetSamples` to replace the channel and reset the cached peaks.
You can reuse the input slice after either call.

## Seek inside a timeline clip

Click or drag the waveform to seek. `OnSeek` receives a fraction of the
whole clip, even when zoomed in. Convert it to timeline units with
`start + duration*fraction`.

::: example waveform
:::

Use `SetCursor(fraction)` for playback updates without triggering `OnSeek`.
`Cursor()` returns the current fraction. Pass `math.NaN()` to hide the
playhead. `Color` sets the trace color
using red, green, blue, and alpha values. The default is teal.
