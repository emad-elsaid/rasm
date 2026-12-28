# Vectorscope

`vectorscope.Vectorscope` plots full-range Rec. 709
chroma from an `image.Image`. Neutral pixels land at the center. Cb
increases to the right and Cr increases upward. Brighter spots indicate
more pixels at the same chroma.

## Read a color sweep

The six colored targets mark 75% color bars. `SkinToneLine` adds a
reference for checking the hue of skin tones.

::: example vectorscope
:::

Pass the initial frame in `Input`. `Init` samples the frame and clears the field.
Use `SetImage(frame)` for later frames.
It samples unpremultiplied red, green, and blue values
from visible pixels and ignores fully transparent pixels. You can reuse
the frame after the call returns.
Pass `nil` to clear the trace and keep the graticule.
