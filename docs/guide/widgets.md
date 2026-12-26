# Widgets

Import `widgets/<name>` and call `<name>.New`. Pass required inputs, then
one `Opt` by value, then children. Use `Opt{}` for defaults. Widgets without
options omit that parameter.

```go
row.New(row.Opt{},
    text.New("Name", text.Opt{}),
    textfield.New("", "Cube", textfield.Opt{}),
)
```

Optional numeric settings take pointers such as `new(12)` or `new(0.0)`.
Pass `nil` to use the default or `new(0.0)` to set an explicit zero.

## Text and actions

Use `text.New` for static text. Buttons, badges, progress bars, panels, disclosures, menu buttons, popovers, and frames also expose their captions through `DisplayText()` and `SetText`.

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

Use `textfield.New` to create a `*textfield.TextField` for single-line editing.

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

`colors.Color` stores four `float32` values from 0 to 1. `colors.Color3(r, g, b)` builds an opaque color.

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
`button.New("Run", button.Opt{Icon: icons.Play()})`. Go links only the artwork
that your app and its widgets reference.

::: example icons
:::

## Next

- [Events and State](/guide/events)
- [Lists, Trees, Grids](/guide/data-views)
