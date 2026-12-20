# Timeline

Use `kit/widgets/timeline` with one time unit throughout: frames, seconds or
elapsed milliseconds. Scroll through tracks, Ctrl-scroll to zoom around the
pointer, or Shift-scroll to pan. Horizontal trackpad gestures pan directly.

## Network waterfall

Click a request to inspect its start time and duration. Each request gets
its own track so concurrent requests stay visible.

::: example timeline
:::

## Animation keyframes and clips

Gold markers show keyframes. Drag the ruler or empty space to scrub in whole
frames or click the embedded button to move to the start of the camera pan.

::: example timeline alternate
:::

`Step` snaps scrubbing; `Format` controls ruler labels. Use `Label` and
`Color` for lightweight intervals. A `Child` receives its own input and uses
its natural width at a point. `OnSelect` receives the index of a clicked
marker or interval. `SetEvents` replaces the data and clears selection.
Call `Select` to restore it and reveal the track without firing the callback.
