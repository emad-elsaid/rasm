# Waveform monitor

`waveformmonitor.WaveformMonitor` plots full-range
Rec. 709 luma from an `image.Image`. Each column shows the distribution
of levels along that column of the picture. Black is 0%, white is 100%,
and brighter traces indicate more pixels at that level.

## Compare luma and channels

Pass the initial frame in `Input`. `Init` samples the frame and clears the field.
Set `Parade: true` to see red, green, and blue side by side.
Each panel spans the full picture width.

::: example waveformmonitor
:::

Call `SetImage(frame)` after changing `Parade` or to analyze a new frame.
It skips fully transparent pixels and reads unpremultiplied red, green, and blue values.
It releases the source before returning.
Pass `nil` to clear the trace and keep the graticule.
