# Widgets

A struct literal holds the widget itself. Set its fields, then call `Init()`
at its final address. The owner initializes its children. Pass pointers when
you share a widget with other code.

```go
name := &textfield.TextField{Text: "Cube"}
form := row.Row{
    Content: []rasm.Widget{&text.Text{String: "Name"}, name},
}
form.Init()
```

An omitted field and an explicit zero mean the same thing. Use `flex.NoGap`
to remove the theme gap, `flex.ZeroBasis` to start at zero pixels,
`number.NoDecimals` to hide decimal places, and `split.CollapseLeft` to
start with the left pane closed.

After initialization, keep the widget at the same address. For a fixed group,
store children as fields and define `ChildCount()` and `Child(i)`.
For a group that grows, add pointers to the container.

## Text and actions

Use `text.Text` for static text and inline captions. Buttons, badges, progress bars, menu buttons, popovers, and frames embed `text.Text` as a child. Panels and disclosures use `Title`. Checkboxes and numeric controls use `Label`.

Set the embedded child's fields directly, as in `button.Button{String: "Save", Bold: true}`. The parent initializes the caption when it joins the widget tree. Call `status.SetText("Ready")` to update a badge and request layout.

- [Documents and developer tools](/reference/components#documents-and-developer-tools)
- [Streaming chat](/guide/chat)
- [Text](/components/text)
- [Button](/components/button)
- [IconButton](/components/icon-button)

## Boolean controls

- [Checkbox](/components/checkbox)
- [Toggle](/components/toggle)
- [Decorator](/components/decorator)

## Numeric controls

- [NumberField](/components/number-field)
- [NumberSlider](/components/number-slider)
- [Int](/components/int)
- [Num](/components/num)

Nodes store numeric values as `float64`. `SetValue` clamps the value, updates
the layout, and sends a notification on change. `SetValueSilent` updates the
value without a notification. Use `SetDefault` to change the value that a reset restores.

## Text input

Use `textfield.TextField` to create a `*textfield.TextField` for single-line editing.

- [TextField](/components/text-field)
- [TextArea](/components/text-area)
- [SearchField](/components/search-field)
- [HotkeyField](/components/hotkey-field)

## Choices

- [Dropdown](/components/dropdown)
- [EnumRow](/components/enum-row)

## Colors

- [ColorSwatch](/components/color-swatch)
- [ColorPicker](/components/color-picker)

Use `color.NRGBA` for widget styles. Color editors use `colors.Color` with
four `float32` values from 0 to 1. See [Colors](./theming#colors).

## Feedback

- [Progress](/components/progress)
- [Meter](/components/meter)
- [Scrollbar](/components/scrollbar)

`Separator` provides vertical space and can draw a line. `Canvas` is an empty
drawing node for custom rendering.

## Timeline

Try the [network waterfall](/components/timeline#network-waterfall) to
inspect overlapping requests.

![Five HTTP requests with overlapping durations and one failure](/timeline-network.png)

Scrub [animation keyframes and clips](/components/timeline#animation-keyframes-and-clips)
or use the embedded button to jump to the camera pan.

![Camera keyframes, easing intervals and audio at frame 48](/timeline-animation.png)

## Icons

Import `github.com/emad-elsaid/rasm/icons` and pass icons directly, for example
`button.Button{Icon: icons.Play()}`. Go links only the artwork
that your app and its widgets reference.

::: example icons
:::

## Next

- [Events and State](/guide/events)
- [Lists, Trees, Grids](/guide/data-views)
