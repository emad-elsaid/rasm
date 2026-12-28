# Timeline

Use `widgets/timeline` with one time unit throughout: frames, seconds, or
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

`Step` aligns ruler ticks and scrubbing to the same grid. `Format` controls ruler labels. Use `Label` and
`BackgroundColor` for lightweight intervals. A `Child` receives its own input and uses
its natural width at a point. `OnSelect` receives the index of a clicked
marker or interval. `SetEvents` replaces the data and clears selection.
Call `Select` to restore it and reveal the track without firing the callback.

## Dope sheet

Drag a point to change its frame or channel. Ctrl-click adds or removes a
point from the selection. Dragging one selected point moves the group.
Shift-drag sets a time range in either direction. `Range` returns the ordered
endpoints and `Selection` returns the selected event indices.
`ClearRange` removes the highlight without calling `OnRange`.

::: example dope-sheet
:::

## Sequence editing

`Editable` enables moving events and trimming either end of a span.
`NoOverlap` rejects overlapping spans on a track but permits touching edges.
The `Step` grid applies to the dragged endpoint or the primary event's start.
`Events` returns a copy of the current preview. `OnEdit` receives one
snapshot on release after a change. Cancel restores the original positions.

`Rows` controls how many tracks fit onscreen. `Tracks` sets fixed labels and
relative heights. A child keeps its full time-scaled width as it scrolls out
of view. Drag the strip along its top edge to edit the clip without activating the child.

The preview and thumbnails below use the bundled MP4. The separate audio
track shows generated pulse-code modulation samples. Scrub the ruler to seek the preview.

::: example sequence
:::
