# Audio waveform

`waveform.New(samples, waveform.Opt{})` copies one channel of pulse-code
modulation samples from a `[]float32` slice. Each pixel column shows its
minimum and maximum, so short peaks remain visible when zoomed out.
At sample-level zoom the trace interpolates between
samples. Values clip to `[-1, 1]`. NaN becomes silence.

## Seek inside a timeline clip

Click or drag the waveform to seek. `OnSeek` receives a fraction of the
whole clip, even when zoomed in. Convert it to timeline units with
`start + duration*fraction`.

::: example waveform
:::

Use `SetCursor(fraction)` for playback updates without triggering `OnSeek`.
`Cursor()` returns the current fraction. Pass `math.NaN()` to hide the
playhead. `SetSamples` replaces the channel. `Opt.Color` sets the trace color
using red, green, blue, and alpha values. The default is teal.
